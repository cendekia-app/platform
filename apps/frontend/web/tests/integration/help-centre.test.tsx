import type { SupportQuestion } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it } from "vitest";

import { pageGuides } from "~/features/help/model/guides";
import { type Access, pageLabel } from "~/features/shell";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";
import { renderApp } from "../render-app";

const base = "*/api/v1/billing/questions";
const question: SupportQuestion = {
  id: "00000000-0000-4000-8000-000000000001",
  subject: "Struk tidak keluar",
  page: "/finance/savings",
  status: "responded",
  askedAt: "2026-12-28T02:00:00Z",
  messages: [
    { id: "m1", fromSchool: true, text: "Struknya tidak keluar.", sentAt: "2026-12-28T02:00:00Z" },
    { id: "m2", fromSchool: false, text: "Coba cetak ulang.", sentAt: "2026-12-28T03:00:00Z" },
  ],
};
const text = "Tombol cetak tidak bisa ditekan.";
type Sent = { key: string | null; unit: string | null; body: unknown };

afterEach(() => sessionStorage.clear());

function open(
  path: string,
  {
    role = "homeroom_teacher",
    guides = true,
    questions = true,
  }: { role?: Access["roles"][number]; guides?: boolean; questions?: boolean } = {},
) {
  const store = createDemoStore(scenario.tenants[0]!);
  const repositories = createDemoRepositories(store);
  const { shell } = repositories;
  const on: Record<string, boolean> = {
    "billing.help_guides": guides,
    "billing.support_questions": questions,
  };
  const unit = store.read().units[0]!.id;
  return renderApp(`${path}${path.includes("?") ? "&" : "?"}unit=${unit}`, {
    ...repositories,
    shell: {
      ...shell,
      getContext: async (scope) => {
        const context = await shell.getContext(scope);
        return {
          ...context,
          flags: context.flags.map(({ key, enabled }) => ({ key, enabled: on[key] ?? enabled })),
          access: { ...context.access, roles: [role] },
        };
      },
    },
  });
}

/** Answers each send with the next reply, and keeps what was sent. */
function answer(path: string, replies: (() => Response)[]) {
  const sent: Sent[] = [];
  server.use(
    http.post(path, async ({ request }) => {
      sent.push({
        key: request.headers.get("Idempotency-Key"),
        unit: request.headers.get("X-Unit-ID"),
        body: await request.json(),
      });
      return replies[Math.min(sent.length, replies.length) - 1]!();
    }),
  );
  return sent;
}
const refuse = (status: number, code: string, title: string) => () =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${code}`, title, status },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
const lost = () => HttpResponse.error();
const saved = () => HttpResponse.json(question, { status: 201 });

const from = (path: string) => `/help?from=${encodeURIComponent(path)}`;
const page = async () => within(await screen.findByRole("main"));
const press = (name: string) => fireEvent.click(screen.getAllByRole("button", { name })[0]!);
async function write() {
  await (await page()).findByText(m.help_mine());
  press(m.help_ask());
  const form = within(await screen.findByRole("dialog"));
  fireEvent.change(form.getByLabelText(m.help_subject()), { target: { value: "Struk hilang" } });
  fireEvent.change(form.getByLabelText(m.help_text()), { target: { value: text } });
  return form;
}

// AC-001
it("leads a homeroom teacher from Setoran Kelas to its guide and back, and sends nothing else", async () => {
  const { router } = open("/finance/savings");
  const main = await page();
  await main.findByRole("heading", { level: 1 });
  const person = await screen.findByRole("button", { name: /Hana Prameswari/ });
  fireEvent.keyDown(person, { key: "Enter" });
  fireEvent.click(await screen.findByRole("menuitem", { name: m.help_title() }));

  const guide = await (await page()).findByRole("link", { name: /Panduan Setoran Kelas/ });
  expect(guide).toHaveAttribute("href", "https://docs.cendekia.app/tabungan/setoran/kelas");
  expect(guide).toHaveAttribute("target", "_blank");
  expect(guide).toHaveAttribute("rel", "noopener noreferrer");
  expect(guide).toHaveAccessibleName(/tab baru/);
  await waitFor(() => expect(document.title).toBe("Pusat Bantuan | Cendekia"));

  press(m.help_back_to({ page: m.nav_class_deposits() }));
  await waitFor(() => expect(router.state.location.pathname).toBe("/finance/savings"));
});

it("offers the guide of the role where a page has none", async () => {
  open(from("/attendance/daily"), { role: "treasurer" });
  const guide = await (await page()).findByRole("link", { name: /Panduan untuk Bendahara/ });
  expect(guide).toHaveAttribute("href", "https://docs.cendekia.app/peran/bendahara");
});

// AC-002
it("names every page that has a guide", () => {
  expect(Object.keys(pageGuides).filter((route) => !pageLabel(route))).toEqual([]);
});

it("keeps guides and questions behind their own switches", async () => {
  open(from("/finance/savings"), { questions: false });
  const main = await page();
  expect(await main.findByRole("link", { name: /Panduan/ })).toBeVisible();
  expect(await main.findByText(m.help_closed())).toBeVisible();
  expect(screen.queryByRole("button", { name: m.help_ask() })).toBeNull();
});

it("shows no docs link while guides are off", async () => {
  open(from("/finance/savings"), { guides: false });
  const main = await page();
  expect(await main.findByText(m.help_mine())).toBeVisible();
  expect(main.queryByRole("link", { name: /Panduan/ })).toBeNull();
  expect(screen.getAllByRole("button", { name: m.help_ask() }).length).toBeGreaterThan(0);
});

it("does not exist with everything off and nothing to read", async () => {
  server.use(http.get(base, () => HttpResponse.json({ items: [] })));
  open("/help", { guides: false, questions: false });
  expect(await (await page()).findByText(m.not_found())).toBeVisible();
});

// AC-003
it("sends a question with the page it is about, never a record, and opens it", async () => {
  server.use(http.get(`${base}/:id`, () => HttpResponse.json(question)));
  const sent = answer(base, [saved]);
  const { router } = open(from("/people-data/students/0199-ab"));
  const form = await write();
  expect(form.getByText(m.help_warning())).toBeVisible();
  press(m.help_send());
  await waitFor(() =>
    expect(router.state.location.pathname).toBe(`/help/questions/${question.id}`),
  );
  expect(sent).toHaveLength(1);
  expect(sent[0]?.body).toEqual({ subject: "Struk hilang", text, page: "/people-data/students" });
  expect(sent[0]?.unit).toBeTruthy();
  expect(sessionStorage).toHaveLength(0);
});

it("points at the field to fix before anything is sent", async () => {
  const sent = answer(base, [saved]);
  open(from("/finance/savings"));
  await (await page()).findByText(m.help_mine());
  press(m.help_ask());
  const form = within(await screen.findByRole("dialog"));
  press(m.help_send());
  const subject = form.getByLabelText(m.help_subject());
  expect(subject).toHaveAccessibleDescription(m.help_subject_length());
  expect(subject).toHaveFocus();
  expect(form.getByLabelText(m.help_text())).toHaveAccessibleDescription(
    new RegExp(m.help_text_length()),
  );
  expect(sent).toHaveLength(0);
});

// AC-007
it.each([
  [422, "personal-data-in-text", "Hapus dulu nomor HP, email, atau NISN dari pesan", undefined],
  [409, "too-many-questions", "Tunggu jawaban pertanyaan yang ada dulu", m.help_five_open()],
  [429, "rate-limited", "Terlalu banyak pesan. Coba lagi nanti", undefined],
  [403, "support-questions-off", "Pertanyaan ke Cendekia belum dibuka", undefined],
  [422, "idempotency-key-reused", "Kunci permintaan sudah digunakan", m.help_changed()],
  [422, "validation-failed", "Tulis pertanyaan lebih lengkap", undefined],
])("tells a %i %s at the field and keeps the text", async (status, code, title, own) => {
  const sent = answer(base, [refuse(status, code, title)]);
  open(from("/finance/savings"));
  const form = await write();
  press(m.help_send());
  const field = form.getByLabelText(m.help_text());
  await waitFor(() =>
    expect(field).toHaveAccessibleDescription(expect.stringContaining(own ?? title)),
  );
  expect(field).toHaveValue(text);
  expect(field).not.toHaveAttribute("readonly");

  // Closing the window loses nothing, and the next try is a request of its own.
  press(m.dialog_close());
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  press(m.help_ask_resume());
  expect(within(await screen.findByRole("dialog")).getByLabelText(m.help_text())).toHaveValue(text);
  press(m.help_send());
  await waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[1]?.key).not.toBe(sent[0]?.key);
});

it("asks what happened to a question whose answer was lost instead of sending a second one", async () => {
  server.use(http.get(`${base}/:id`, () => HttpResponse.json(question)));
  const limited = refuse(429, "rate-limited", "Terlalu banyak permintaan");
  const failed = refuse(503, "service-unavailable", "Pertanyaan belum bisa diproses");
  const sent = answer(base, [lost, failed, limited, saved]);
  const { router } = open(from("/finance/savings"));
  const form = await write();
  press(m.help_send());
  // Not a refusal: the text is locked, also after a second failure and a refusal that says nothing about it.
  for (const tries of [1, 2, 3]) {
    const check = await form.findByRole("button", { name: m.help_check() });
    expect(sent).toHaveLength(tries);
    expect(form.getByText(m.help_unsure())).toBeVisible();
    expect(form.getByLabelText(m.help_text())).toHaveAttribute("readonly");
    fireEvent.click(check);
    await waitFor(() => expect(sent).toHaveLength(tries + 1));
  }
  await waitFor(() => expect(router.state.location.pathname).toContain(question.id));
  expect(new Set(sent.map(({ key }) => key)).size).toBe(1);
  expect(new Set(sent.map(({ body }) => JSON.stringify(body))).size).toBe(1);
});

it("keeps the key of an unanswered question for after a reload", async () => {
  const sent = answer(base, [lost]);
  open(from("/finance/savings"));
  const form = await write();
  press(m.help_send());
  await form.findByRole("button", { name: m.help_check() });
  const stored = sessionStorage.getItem(sessionStorage.key(0) ?? "");
  expect(JSON.parse(stored ?? "{}")).toMatchObject({ unsure: true, key: sent[0]?.key });
});

// AC-004
it("shows who answers next, and a message on an answered question goes back to Cendekia", async () => {
  server.use(http.get(`${base}/:id`, () => HttpResponse.json(question)));
  const next: SupportQuestion = {
    ...question,
    status: "open",
    messages: [
      ...question.messages,
      { id: "m3", fromSchool: true, text: "Masih gagal.", sentAt: "2026-12-28T04:00:00Z" },
    ],
  };
  const sent = answer(`${base}/:id/messages`, [() => HttpResponse.json(next, { status: 201 })]);
  open(`/help/questions/${question.id}?from=${encodeURIComponent("/finance/savings")}`);
  const main = await page();
  expect(await main.findByText(m.help_responded_done())).toBeVisible();
  expect(main.getAllByRole("listitem").map((row) => row.textContent)).toEqual([
    expect.stringContaining("Struknya tidak keluar."),
    expect.stringContaining("Coba cetak ulang."),
  ]);
  expect(main.getByRole("button", { name: /Kembali ke Setoran Kelas/ })).toBeVisible();

  const field = main.getByLabelText(m.help_reply());
  press(m.help_send_message());
  expect(field).toHaveAccessibleDescription(expect.stringContaining(m.help_message_empty()));
  fireEvent.change(field, { target: { value: "Masih gagal." } });
  press(m.help_send_message());
  expect(await main.findByText(m.help_open_done())).toBeVisible();
  expect(main.getAllByRole("listitem")).toHaveLength(3);
  expect(field).toHaveValue("");
  expect(sent[0]?.body).toEqual({ text: "Masih gagal." });
});

it("says that a solved question opens again", async () => {
  server.use(http.get(`${base}/:id`, () => HttpResponse.json({ ...question, status: "resolved" })));
  open(`/help/questions/${question.id}`);
  expect(await (await page()).findByText(m.help_resolved_next())).toBeVisible();
});

// AC-005: the notice leads to this address.
it("opens a question from its notice while sending is off, to read only", async () => {
  server.use(http.get(`${base}/:id`, () => HttpResponse.json(question)));
  open(`/help/questions/${question.id}`, { guides: false, questions: false });
  const main = await page();
  expect(await main.findByText("Coba cetak ulang.")).toBeVisible();
  expect(main.getByText(m.help_closed())).toBeVisible();
  expect(main.queryByRole("textbox")).toBeNull();
});

// AC-006
it("treats somebody else's question as one that does not exist", async () => {
  server.use(http.get(`${base}/:id`, refuse(404, "not-found", "Pertanyaan tidak ditemukan")));
  open(`/help/questions/${question.id}`);
  expect(await (await page()).findByText(m.not_found())).toBeVisible();
});

it("offers another try when the questions cannot be read", async () => {
  let down = true;
  server.use(
    http.get(base, () => (down ? HttpResponse.error() : HttpResponse.json({ items: [question] }))),
  );
  open("/help");
  const main = await page();
  const again = await main.findByRole("button", { name: m.error_retry() });
  down = false;
  fireEvent.click(again);
  expect(await main.findByText(question.subject)).toBeVisible();
});
