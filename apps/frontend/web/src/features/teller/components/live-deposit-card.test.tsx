import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../../../mocks/server";
import { LiveDepositCard } from "./live-deposit-card";

const CLASS = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));

const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";

const problem = (status: number, type: string, title: string) =>
  HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

const aisyah = {
  accountId: ACCOUNT,
  accountStatus: "active",
  basis: "student_weekday_median",
  depositedTodayAmount: 0,
  studentId: "s1",
  studentName: "Aisyah Putri",
  suggestedAmount: 10_000,
};

const account = {
  id: ACCOUNT,
  studentId: "s1",
  studentName: "Aisyah Putri",
  classGroupId: CLASS,
  status: "active",
  balance: 50_000,
  pendingAmount: 4_000,
};

const usual = (fields: Record<string, unknown> = {}) =>
  http.get("*/savings/deposit-suggestions", ({ request }) => {
    // The backend refuses anything but exactly one of classGroupId and accountId.
    expect(new URL(request.url).searchParams.get("accountId")).toBe(ACCOUNT);
    return HttpResponse.json({ postedOn: "2026-12-20", items: [{ ...aisyah, ...fields }] });
  });
const roster = (...accounts: object[]) => [
  http.get("*/savings/accounts", () => HttpResponse.json({ items: accounts })),
  http.get("*/class-groups", () => HttpResponse.json({ items: [{ id: CLASS, name: "4A" }] })),
];

function renderCard() {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider repositories={apiRepositories}>
        <LiveDepositCard />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}

async function pickStudent() {
  fireEvent.change(await screen.findByLabelText(m.teller_find()), {
    target: { value: "aisy" },
  });
  fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
  // The usual amount arrives after the form opens.
  await waitFor(() => expect(recordButton()).toBeEnabled());
}

const CARD = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77";
const CODE = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".slice(0, 26);
const KEY = /^[A-Za-z0-9_-]{1,64}$/;
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

type Sent = { key: string | null; body: { cardId?: string; amount: number } };

/** A deposit endpoint that records what it was sent; the contract needs an Idempotency-Key and a UUID cardId. */
function recordDeposits(sent: Sent[], answer: () => Response) {
  return http.post("*/savings/deposits/teller", async ({ request }) => {
    sent.push({
      key: request.headers.get("Idempotency-Key"),
      body: (await request.json()) as Sent["body"],
    });
    return answer();
  });
}

const created = () =>
  HttpResponse.json(
    { id: "d1", count: 1, total: 10_000, lines: [{ receiptNumber: "RC-0042", amount: 10_000 }] },
    { status: 201 },
  );

const scanned = (status: "active" | "blocked") =>
  http.post("*/savings/cards/lookup", async ({ request }) => {
    expect(request.url).not.toContain(CODE);
    expect(await request.json()).toEqual({ cardCode: CODE });
    return HttpResponse.json({
      items: [
        {
          id: ACCOUNT,
          studentId: "s1",
          studentName: "Aisyah Putri",
          status: "active",
          balance: 50_000,
          card: { id: CARD, status, version: 1 },
        },
      ],
    });
  });

const recordButton = () => screen.getByRole("button", { name: m.teller_record() });

async function scanCard() {
  // A USB card reader types the printed code into the search field and presses Enter.
  const field = await screen.findByLabelText(m.teller_find());
  fireEvent.change(field, { target: { value: `CDK1:${CODE}` } });
  fireEvent.submit(field.closest("form")!);
}

/** A promise settled from outside, to hold a response until the test lets it go. */
function deferred() {
  const { promise, resolve } = Promise.withResolvers<void>();
  return { promise, release: resolve };
}

afterEach(() => {
  vi.unstubAllGlobals();
  Reflect.deleteProperty(navigator, "mediaDevices");
});

describe("live teller desk", () => {
  it("uses the posting-day receipt instead of the class shown at selection", async () => {
    server.use(
      ...roster(account),
      usual(),
      recordDeposits([], () =>
        HttpResponse.json(
          {
            id: "d1",
            channel: "teller",
            count: 1,
            total: 10_000,
            lines: [{ receiptNumber: "RC-0042", amount: 10_000 }],
          },
          { status: 201 },
        ),
      ),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    expect(await screen.findByText("Rombel: Belum ada rombel")).toBeVisible();
    expect(screen.queryByText("4A")).toBeNull();
  });

  it("offers manual entry when the camera permission is denied", async () => {
    server.use(...roster(account), usual());
    const getUserMedia = vi
      .fn<MediaDevices["getUserMedia"]>()
      .mockRejectedValue(new DOMException("Denied", "NotAllowedError"));
    vi.stubGlobal(
      "BarcodeDetector",
      class {
        detect() {
          return Promise.resolve([]);
        }
      },
    );
    Object.defineProperty(navigator, "mediaDevices", {
      configurable: true,
      value: { getUserMedia },
    });
    renderCard();
    fireEvent.click(await screen.findByRole("button", { name: m.teller_scan_card() }));
    expect(await screen.findByText(m.teller_camera_denied())).toBeVisible();
    expect(getUserMedia).toHaveBeenCalledOnce();
    expect(screen.getByLabelText(m.teller_find())).toHaveFocus();
  });
  it("retries a failed print without repeating the deposit", async () => {
    const sent: Sent[] = [];
    let prints = 0;
    server.use(
      ...roster(account),
      usual(),
      recordDeposits(sent, created),
      http.get("*/savings/deposits/d1/receipts", () => {
        prints++;
        return HttpResponse.error();
      }),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    const print = await screen.findByRole("button", { name: m.teller_print() });
    expect(screen.getByRole("button", { name: m.teller_next() })).toHaveFocus();
    fireEvent.click(print);
    expect(await screen.findByText(m.savings_accounts_print_failed())).toBeVisible();
    fireEvent.click(print);
    await waitFor(() => expect(prints).toBe(2));
    expect(sent).toHaveLength(1);
  });
  it("offers manual search after refusal and sends duplicate scans once", async () => {
    const gate = deferred();
    let hits = 0;
    server.use(
      ...roster(account),
      usual(),
      http.post("*/savings/cards/lookup", async () => {
        hits++;
        await gate.promise;
        return problem(403, "forbidden", "Ditolak");
      }),
    );
    renderCard();
    await scanCard();
    fireEvent.submit(screen.getByLabelText(m.teller_find()).closest("form")!);
    gate.release();
    await screen.findByRole("alert");
    expect(screen.getByLabelText(m.teller_find())).toHaveFocus();
    expect(hits).toBe(1);
  });
  it("records a manual deposit under an Idempotency-Key, without a card", async () => {
    const sent: Sent[] = [];
    server.use(...roster(account), usual(), recordDeposits(sent, created));
    renderCard();
    await pickStudent();
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent[0]?.key).toMatch(KEY);
    expect(sent[0]?.body.cardId).toBeUndefined();
  });

  it("scans the card code, then sends the card's UUID as cardId under an Idempotency-Key", async () => {
    const sent: Sent[] = [];
    server.use(...roster(account), usual(), scanned("active"), recordDeposits(sent, created));
    renderCard();
    await scanCard();
    expect(await screen.findByText("Aisyah Putri", { selector: "strong" })).toBeVisible();
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "10000" } });
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent[0]?.key).toMatch(KEY);
    expect(sent[0]?.body.cardId).toMatch(UUID);
    expect(sent[0]?.body.cardId).toBe(CARD);
  });

  it("says a blocked card before any deposit is sent", async () => {
    const sent: Sent[] = [];
    server.use(...roster(account), usual(), scanned("blocked"), recordDeposits(sent, created));
    renderCard();
    await scanCard();
    expect(await screen.findByRole("alert")).toHaveTextContent(m.teller_card_is_blocked());
    expect(screen.queryByRole("button", { name: m.teller_record() })).toBeNull();
    expect(sent).toEqual([]);
  });

  it("retries a lost answer under the same key, and a changed amount under a new one", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      ...roster(account),
      usual(),
      recordDeposits(sent, () => (++n < 3 ? HttpResponse.error() : created())),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    await screen.findByRole("alert");
    fireEvent.click(recordButton());
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]?.key).toBe(sent[0]?.key);
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "20000" } });
    fireEvent.click(recordButton());
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent[2]?.key).not.toBe(sent[0]?.key);
  });

  it("says a blocked card in plain words when the deposit itself is refused", async () => {
    server.use(
      ...roster(account),
      usual(),
      recordDeposits([], () => problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman.")),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByRole("alert")).toHaveTextContent(m.teller_card_blocked());
  });

  it("says access is refused, and offers a retry when the list fails", async () => {
    server.use(...roster());
    server.use(http.get("*/savings/accounts", () => problem(403, "forbidden", "Ditolak")));
    renderCard();
    expect(await screen.findByText(m.status_forbidden_title())).toBeVisible();
    cleanup();
    server.use(http.get("*/savings/accounts", () => problem(500, "internal", "Gagal")));
    renderCard();
    await screen.findByRole("button", { name: m.error_retry() });
    server.use(...roster(account));
    fireEvent.click(await screen.findByRole("button", { name: m.error_retry() }));
    expect(await screen.findByLabelText(m.teller_find())).toBeVisible();
  });

  it("waits for the roster before explaining an empty desk", async () => {
    const { promise, release } = deferred();
    server.use(
      ...roster(),
      http.get("*/savings/accounts", async () => {
        await promise;
        return HttpResponse.json({ items: [] });
      }),
    );
    renderCard();
    expect(screen.getByRole("status", { name: m.cs_loading() })).toBeVisible();
    expect(screen.queryByText(m.teller_no_accounts())).toBeNull();
    release();
    expect(await screen.findByText(m.teller_no_accounts())).toBeVisible();
    expect(screen.queryByLabelText(m.teller_find())).toBeNull();
  });

  it("keeps a typed amount when the suggestion arrives later, including an explicit zero", async () => {
    const { promise, release } = deferred();
    server.use(
      ...roster(account),
      http.get("*/savings/deposit-suggestions", async () => {
        await promise;
        return HttpResponse.json({
          postedOn: "2026-12-20",
          items: [{ ...aisyah, depositedTodayAmount: 3000 }],
        });
      }),
    );
    renderCard();
    const find = await screen.findByLabelText(m.teller_find());
    fireEvent.change(find, { target: { value: "aisy" } });
    fireEvent.submit(find.closest("form")!);
    const field = screen.getByLabelText(m.teller_amount());
    fireEvent.change(field, { target: { value: "8000" } });
    fireEvent.change(field, { target: { value: "" } });
    release();
    expect(await screen.findByText(formatRupiah(3000))).toBeVisible();
    expect(field).toHaveValue("");
    expect(recordButton()).toBeDisabled();
    expect(screen.getByRole("alert")).toHaveTextContent(m.cash_need_amount());
    fireEvent.click(screen.getByRole("button", { name: /20[.]000/ }));
    expect(field).toHaveValue("20.000");
    expect(recordButton()).toBeEnabled();
  });

  it("does not open a closed account", async () => {
    server.use(...roster({ ...account, status: "closed" }));
    renderCard();
    const field = await screen.findByLabelText(m.teller_find());
    fireEvent.change(field, { target: { value: "aisyah" } });
    expect(screen.getByRole("button", { name: /Aisyah Putri/ })).toBeDisabled();
    fireEvent.submit(field.closest("form")!);
    expect(screen.queryByLabelText(m.teller_amount())).toBeNull();
  });

  it("omits a known zero pending amount and shows the posted balance", async () => {
    server.use(...roster({ ...account, pendingAmount: 0 }), usual());
    renderCard();
    await pickStudent();
    expect(screen.getByText(formatRupiah(account.balance), { selector: "dd" })).toBeVisible();
    expect(screen.queryByText(m.teller_waiting())).toBeNull();
    expect(screen.queryByText(m.teller_waiting_withheld())).toBeNull();
  });

  it("ignores a held Enter key and keeps the amount fixed until the receipt arrives", async () => {
    const { promise, release } = deferred();
    let count = 0;
    server.use(
      ...roster(account),
      usual(),
      http.post("*/savings/deposits/teller", async () => {
        count++;
        await promise;
        return created();
      }),
    );
    renderCard();
    await pickStudent();
    const field = screen.getByLabelText(m.teller_amount());
    expect(field).toHaveFocus();
    expect(fireEvent.keyDown(recordButton(), { key: "Enter", repeat: true })).toBe(false);
    expect(fireEvent.keyDown(field, { key: "Enter", repeat: true })).toBe(false);
    expect(count).toBe(0);
    const form = field.closest("form")!;
    fireEvent.submit(form);
    fireEvent.submit(form);
    await waitFor(() => expect(count).toBe(1));
    expect(field).toBeDisabled();
    expect(screen.getByRole("button", { name: /20[.]000/ })).toBeDisabled();
    release();
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(screen.getByText("4A")).toBeVisible();
    const next = screen.getByRole("button", { name: m.teller_next() });
    expect(next).toHaveFocus();
    fireEvent.click(next);
    expect(await screen.findByLabelText(m.teller_find())).toHaveFocus();
    expect(count).toBe(1);
  });

  it("opens the only match on Enter and never writes withheld cash as zero", async () => {
    const { pendingAmount: _, ...withheld } = account;
    server.use(...roster(withheld), usual());
    renderCard();
    const field = await screen.findByLabelText(m.teller_find());
    fireEvent.change(field, { target: { value: "aisyah" } });
    fireEvent.submit(field.closest("form")!);
    expect(await screen.findByText(m.teller_waiting_withheld())).toBeVisible();
    expect(screen.queryByText(formatRupiah(0))).toBeNull();
  });

  it("adds a recorded deposit to the student's waiting cash, not to the balance", async () => {
    server.use(
      ...roster(account),
      usual(),
      http.post("*/savings/deposits/teller", () =>
        HttpResponse.json(
          {
            id: "d1",
            count: 1,
            total: 10_000,
            lines: [
              {
                accountId: ACCOUNT,
                receiptNumber: "RC-0042",
                amount: 10_000,
                status: "pending",
              },
            ],
          },
          { status: 201 },
        ),
      ),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    fireEvent.click(await screen.findByRole("button", { name: m.teller_next() }));
    await pickStudent();
    expect(screen.getByText(formatRupiah(14_000))).toBeVisible();
    expect(screen.getByText(formatRupiah(50_000), { selector: "dd" })).toBeVisible();
  });

  it("reuses the key when the teller changes student and picks the same deposit again", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      ...roster(account),
      usual(),
      recordDeposits(sent, () => (++n === 1 ? HttpResponse.error() : created())),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    await screen.findByRole("alert");
    fireEvent.click(screen.getByRole("button", { name: m.teller_change() }));
    await pickStudent();
    fireEvent.click(recordButton());
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent).toHaveLength(2);
    expect(sent[1]?.key).toBe(sent[0]?.key);
  });

  it("keeps an earlier unresolved amount's key when another amount for the same student is also unresolved", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      ...roster(account),
      usual(),
      recordDeposits(sent, () => (++n <= 2 ? HttpResponse.error() : created())),
    );
    renderCard();
    await pickStudent();
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "10000" } });
    fireEvent.click(recordButton());
    await screen.findByRole("alert");
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "20000" } });
    fireEvent.click(recordButton());
    await waitFor(() => expect(sent).toHaveLength(2));
    // Back to the first amount: its answer was lost too, so it goes again under its own first key.
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "10000" } });
    fireEvent.click(recordButton());
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent[2]?.body.amount).toBe(10_000);
    expect(sent[2]?.key).toBe(sent[0]?.key);
    expect(sent[1]?.key).not.toBe(sent[0]?.key);
  });

  it("keeps the other amount's key after one deposit is acknowledged", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      ...roster(account),
      usual(),
      recordDeposits(sent, () => (++n === 1 ? HttpResponse.error() : created())),
    );
    renderCard();
    await pickStudent();
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "10000" } });
    fireEvent.click(recordButton());
    await screen.findByRole("alert");
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "20000" } });
    fireEvent.click(recordButton());
    fireEvent.click(await screen.findByRole("button", { name: m.teller_next() }));
    await pickStudent();
    fireEvent.change(screen.getByLabelText(m.teller_amount()), { target: { value: "10000" } });
    fireEvent.click(recordButton());
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent).toHaveLength(3);
    expect(sent[2]?.key).toBe(sent[0]?.key);
  });

  it("cannot change student while a deposit is being sent, so the receipt is always shown", async () => {
    const { promise: gate, release } = deferred();
    server.use(
      ...roster(account),
      usual(),
      http.post("*/savings/deposits/teller", async () => {
        await gate;
        return created();
      }),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    await waitFor(() =>
      expect(screen.getByRole("button", { name: m.teller_change() })).toBeDisabled(),
    );
    release();
    expect(await screen.findByText("RC-0042")).toBeVisible();
  });

  it("opens a scanned card with the student's class, usual amount and today's total", async () => {
    server.use(
      ...roster(account),
      scanned("active"),
      usual({ suggestedAmount: 12_000, depositedTodayAmount: 3_000 }),
    );
    renderCard();
    await scanCard();
    expect(await screen.findByText("Aisyah Putri", { selector: "strong" })).toBeVisible();
    expect(screen.getByText("4A")).toBeVisible();
    await waitFor(() => expect(screen.getByLabelText(m.teller_amount())).toHaveValue("12.000"));
    expect(screen.getByText(formatRupiah(3_000))).toBeVisible();
  });
});
