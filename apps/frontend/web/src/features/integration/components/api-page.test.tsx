import type { ApiKey, Webhook, WebhookDelivery } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import type { Access } from "../model/access";
import { ApiPage } from "./api-page";

const key = (over: Partial<ApiKey>): ApiKey => ({
  id: "k1",
  receiver: "Perpustakaan digital",
  purpose: "Daftar anggota",
  data: ["classes", "students"],
  test: false,
  expiresOn: "2027-06-30",
  tail: "ab12",
  state: "waiting",
  mine: false,
  askedBy: "Staf operator",
  askedAt: "2026-12-26T01:00:00Z",
  approvedBy: "",
  ...over,
});
const hook = (over: Partial<Webhook>): Webhook => ({
  id: "w1",
  address: "https://perpustakaan.example/pesan",
  events: ["student.created"],
  on: true,
  failed: false,
  retrying: false,
  createdAt: "2026-12-26T01:00:00Z",
  ...over,
});
const operator: Access = {
  askKey: true,
  approveKey: false,
  endKey: true,
  readWebhooks: true,
  addWebhook: true,
  changeWebhook: true,
};
const principal: Access = {
  ...operator,
  askKey: false,
  approveKey: true,
  addWebhook: false,
  changeWebhook: false,
};

function open(
  can: Access,
  {
    keys = [],
    hooks = [],
    messages = [],
  }: { keys?: ApiKey[]; hooks?: Webhook[]; messages?: WebhookDelivery[] },
) {
  const sent: { path: string; body?: unknown }[] = [];
  const note = async (request: Request) => {
    const text = await request.text();
    sent.push({
      path: new URL(request.url).pathname.replace("/api/v1/integration", ""),
      ...(text ? { body: JSON.parse(text) } : {}),
    });
  };
  const at = "*/api/v1/integration";
  server.use(
    http.get(`${at}/keys`, () => HttpResponse.json({ items: keys })),
    http.get(`${at}/keys/:id/calls`, () =>
      HttpResponse.json({
        items: [
          {
            at: "2026-12-26T02:00:00Z",
            operation: "listOpenStudents",
            status: 200,
            milliseconds: 8,
          },
          {
            at: "2026-12-26T02:01:00Z",
            operation: "listOpenAbsences",
            status: 403,
            milliseconds: 1,
          },
        ],
      }),
    ),
    http.post(`${at}/keys/:id/:step`, async ({ request }) => {
      await note(request);
      return HttpResponse.json(key({ state: "active" }));
    }),
    http.get(`${at}/webhooks`, () => HttpResponse.json({ items: hooks })),
    http.get(`${at}/webhooks/:id/deliveries`, () => HttpResponse.json({ items: messages })),
    http.post(`${at}/webhooks`, async ({ request }) => {
      await note(request);
      return HttpResponse.json({ webhook: hook({}), secret: "whsec_sekali" }, { status: 201 });
    }),
    http.post(`${at}/webhooks/:id/switch`, async ({ request }) => {
      await note(request);
      return HttpResponse.json(hook({}));
    }),
  );
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <ApiPage unit="unit-1" can={can} />
      <Toaster />
    </QueryClientProvider>,
  );
  return sent;
}
const press = (name: string | RegExp, within_ = screen as Pick<typeof screen, "getAllByRole">) =>
  fireEvent.click(within_.getAllByRole("button", { name })[0]!);

describe("ApiPage", () => {
  it("lets the principal read a request and approve it", async () => {
    const sent = open(principal, { keys: [key({})] });
    fireEvent.click(await screen.findByRole("button", { name: /Perpustakaan digital/ }));
    const sheet = within(await screen.findByRole("dialog"));
    expect(sheet.getByText("Staf operator")).toBeVisible();
    expect(sheet.getByText("Kelas, Siswa")).toBeVisible();
    press(m.api_approve(), sheet);
    expect(
      await screen.findByText(m.api_approved({ receiver: "Perpustakaan digital" })),
    ).toBeVisible();
    expect(sent).toEqual([{ path: "/keys/k1/approve" }]);
  });

  it("does not let anybody approve their own request", async () => {
    open(principal, { keys: [key({ mine: true })] });
    fireEvent.click(await screen.findByRole("button", { name: /Perpustakaan digital/ }));
    const sheet = within(await screen.findByRole("dialog"));
    expect(sheet.getByText(m.api_waits_other())).toBeVisible();
    expect(sheet.queryByRole("button", { name: m.api_approve() })).toBeNull();
    expect(sheet.getByRole("button", { name: m.api_cancel() })).toBeVisible();
  });

  it("shows what was asked with a key and ends it only after a second yes", async () => {
    const sent = open(operator, {
      keys: [key({ state: "active", approvedAt: "2026-12-26T01:30:00Z", approvedBy: "Kepala" })],
    });
    fireEvent.click(await screen.findByRole("button", { name: /Perpustakaan digital/ }));
    const sheet = within(await screen.findByRole("dialog"));
    expect(await sheet.findByText(m.api_open_students())).toBeVisible();
    expect(sheet.getByText(m.api_call_refused({ code: 403 }))).toBeVisible();
    press(m.api_end(), sheet);
    const asked = within(await screen.findByRole("alertdialog"));
    expect(sent).toEqual([]);
    press(m.api_end(), asked);
    expect(await screen.findByText(m.api_ended())).toBeVisible();
    expect(sent).toEqual([{ path: "/keys/k1/revoke" }]);
  });

  it("keeps ended keys out of the way", async () => {
    open(principal, {
      keys: [
        key({ state: "active", approvedAt: "x" }),
        key({ id: "k2", receiver: "Situs lama", state: "ended" }),
      ],
    });
    expect(await screen.findByText("Perpustakaan digital")).toBeVisible();
    expect(screen.queryByText("Situs lama")).toBeNull();
    fireEvent.click(screen.getByRole("tab", { name: new RegExp(m.api_keys_past()) }));
    expect(screen.getByText("Situs lama")).toBeVisible();
    expect(screen.getByText(m.api_key_cancelled())).toBeVisible();
  });

  it("adds an address and shows its secret until the person has kept it", async () => {
    const sent = open(operator, {});
    expect(await screen.findByText(m.api_hooks_none())).toBeVisible();
    press(m.api_hook_add());
    const form = within(await screen.findByRole("dialog"));
    const address = form.getByRole("textbox", { name: m.api_address() });
    fireEvent.change(address, { target: { value: "http://perpustakaan.example/pesan" } });
    press(m.api_hook_add(), form);
    expect(await form.findByText(m.api_address_invalid())).toBeVisible();
    fireEvent.change(address, { target: { value: "https://perpustakaan.example/pesan" } });
    fireEvent.click(form.getByRole("checkbox", { name: m.api_event_class() }));
    press(m.api_hook_add(), form);
    const secret = within(await screen.findByRole("alertdialog"));
    expect(secret.getByText("whsec_sekali")).toBeVisible();
    fireEvent.keyDown(secret.getByText("whsec_sekali"), { key: "Escape" });
    expect(screen.getByText("whsec_sekali")).toBeVisible();
    press(m.api_secret_kept(), secret);
    await waitFor(() => expect(screen.queryByText("whsec_sekali")).toBeNull());
    expect(sent).toEqual([
      {
        path: "/webhooks",
        body: {
          address: "https://perpustakaan.example/pesan",
          events: ["student.created", "student.status_changed"],
        },
      },
    ]);
  });

  it("says why an address stopped, and starts it again", async () => {
    const sent = open(operator, {
      hooks: [hook({ on: false, failed: true })],
      messages: [
        {
          id: "msg_1",
          event: "student.created",
          createdAt: "2026-12-26T01:00:00Z",
          outcome: "failed",
          attempts: 8,
          status: 0,
        },
      ],
    });
    fireEvent.click(await screen.findByRole("button", { name: /perpustakaan.example/ }));
    const sheet = within(await screen.findByRole("dialog"));
    expect(sheet.getByText(m.api_hook_gave_up())).toBeVisible();
    expect(await sheet.findByText(m.api_no_answer())).toBeVisible();
    expect(sheet.queryByRole("button", { name: m.api_hook_test() })).toBeNull();
    fireEvent.click(sheet.getByRole("switch", { name: m.api_hook_switch() }));
    await waitFor(() =>
      expect(sent).toEqual([{ path: "/webhooks/w1/switch", body: { on: true } }]),
    );
  });
});
