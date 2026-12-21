import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../../../mocks/server";
import { LiveDepositCard } from "./live-deposit-card";

const CLASS = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
let scope: { chosen: boolean; className: string | null; classGroupId: string | null } = {
  chosen: true,
  className: "4A",
  classGroupId: CLASS,
};
vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"], useClassScope: () => scope }));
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

/** The backend's rule: exactly one of classGroupId and accountId, else 422 class-group-required. */
const suggestionsFor = (seen: URLSearchParams[] = []) =>
  http.get("*/savings/deposit-suggestions", ({ request }) => {
    const q = new URL(request.url).searchParams;
    seen.push(q);
    if (!q.get("classGroupId") === !q.get("accountId"))
      return problem(422, "class-group-required", "Pilih kelas terlebih dahulu");
    return HttpResponse.json({ postedOn: "2026-12-20", items: [aisyah] });
  });
const students = suggestionsFor();

function renderCard() {
  server.use(http.get("*/savings/receipts", () => HttpResponse.json({ items: [] })));
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider repositories={apiRepositories}>
        <LiveDepositCard canHand />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}

async function pickStudent() {
  fireEvent.change(await screen.findByLabelText(m.teller_search_name()), {
    target: { value: "aisy" },
  });
  fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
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
          balance: 0,
          card: { id: CARD, status, version: 1 },
        },
      ],
    });
  });

const recordButton = () => screen.getByRole("button", { name: m.teller_record() });

async function scanCard() {
  fireEvent.change(await screen.findByLabelText(m.teller_card_code()), { target: { value: CODE } });
  fireEvent.click(screen.getByRole("button", { name: m.teller_scan_card() }));
}

/** A promise settled from outside, to hold a response until the test lets it go. */
function deferred() {
  const { promise, resolve } = Promise.withResolvers<void>();
  return { promise, release: resolve };
}

afterEach(() => {
  vi.unstubAllGlobals();
  Reflect.deleteProperty(navigator, "mediaDevices");
  scope = { chosen: true, className: "4A", classGroupId: CLASS };
});

describe("live teller desk", () => {
  it("offers manual entry when the camera permission is denied", async () => {
    server.use(students);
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
    fireEvent.click(await screen.findByRole("button", { name: m.teller_camera() }));
    expect(await screen.findByText(m.teller_camera_denied())).toBeVisible();
    expect(getUserMedia).toHaveBeenCalledOnce();
    fireEvent.click(screen.getByRole("button", { name: m.savings_accounts_scan_manual() }));
    expect(screen.getByLabelText(m.teller_search_name())).toHaveFocus();
  });
  it("waits for the receipt and retries a failed print without repeating the deposit", async () => {
    const sent: Sent[] = [];
    server.use(students, recordDeposits(sent, created));
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    const reload = await screen.findByRole("button", { name: m.savings_accounts_reload() });
    expect(screen.queryByRole("button", { name: m.teller_print() })).toBeNull();
    const receipt = {
      id: "r1",
      depositId: "d1",
      number: "RC-0042",
      studentName: "Aisyah",
      balanceAfter: 0,
      amount: 10000,
    };
    let prints = 0;
    server.use(
      http.get("*/savings/receipts", () => HttpResponse.json({ items: [receipt] })),
      http.get("*/savings/receipts/r1", () => HttpResponse.json(receipt)),
      http.get("*/savings/deposits/d1/receipts", () => {
        prints++;
        return HttpResponse.error();
      }),
    );
    fireEvent.click(reload);
    const print = await screen.findByRole("button", { name: m.teller_print() });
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
      students,
      http.post("*/savings/cards/lookup", async () => {
        hits++;
        await gate.promise;
        return problem(403, "forbidden", "Ditolak");
      }),
    );
    renderCard();
    await scanCard();
    fireEvent.submit(screen.getByLabelText(m.teller_card_code()).closest("form")!);
    gate.release();
    fireEvent.click(await screen.findByRole("button", { name: m.savings_accounts_scan_manual() }));
    expect(screen.getByLabelText(m.teller_search_name())).toHaveFocus();
    expect(hits).toBe(1);
  });
  it("records a manual deposit under an Idempotency-Key, without a card", async () => {
    const sent: Sent[] = [];
    server.use(students, recordDeposits(sent, created));
    renderCard();
    await pickStudent();
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByText("RC-0042")).toBeVisible();
    expect(sent[0]?.key).toMatch(KEY);
    expect(sent[0]?.body.cardId).toBeUndefined();
  });

  it("scans the card code, then sends the card's UUID as cardId under an Idempotency-Key", async () => {
    const sent: Sent[] = [];
    server.use(students, scanned("active"), recordDeposits(sent, created));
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
    server.use(students, scanned("blocked"), recordDeposits(sent, created));
    renderCard();
    await scanCard();
    expect(await screen.findByRole("alert")).toHaveTextContent(m.teller_card_blocked());
    expect(screen.queryByRole("button", { name: m.teller_record() })).toBeNull();
    expect(sent).toEqual([]);
  });

  it("retries a lost answer under the same key, and a changed amount under a new one", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      students,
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
      students,
      recordDeposits([], () => problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman.")),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(screen.getByRole("button", { name: m.teller_record() }));
    expect(await screen.findByRole("alert")).toHaveTextContent(m.teller_card_blocked());
  });

  it("says the list is unavailable on 501", async () => {
    server.use(
      http.get("*/savings/deposit-suggestions", () =>
        problem(501, "not-implemented", "Fitur ini belum tersedia"),
      ),
    );
    renderCard();
    expect(await screen.findByText(m.teller_unavailable())).toBeVisible();
  });

  it("asks for a class first and requests nothing without one", async () => {
    scope = { chosen: false, className: null, classGroupId: null };
    const seen: URLSearchParams[] = [];
    server.use(suggestionsFor(seen));
    renderCard();
    expect(await screen.findByText(m.teller_choose_class())).toBeVisible();
    expect(seen).toEqual([]);
  });

  it("lists the chosen class and nothing else", async () => {
    const seen: URLSearchParams[] = [];
    server.use(suggestionsFor(seen));
    renderCard();
    await pickStudent();
    expect(seen.map((q) => [q.get("classGroupId"), q.get("accountId")])).toEqual([[CLASS, null]]);
  });

  it("keeps the receipt when the list fails to refresh after an accepted deposit", async () => {
    let calls = 0;
    server.use(
      http.get("*/savings/deposit-suggestions", () =>
        ++calls === 1
          ? HttpResponse.json({ postedOn: "2026-12-20", items: [aisyah] })
          : problem(500, "internal", "Gagal"),
      ),
      recordDeposits([], created),
    );
    renderCard();
    await pickStudent();
    fireEvent.click(recordButton());
    expect(await screen.findByText("RC-0042")).toBeVisible();
    await waitFor(() => expect(calls).toBeGreaterThan(1));
    expect(screen.getByText("RC-0042")).toBeVisible();
  });

  it("reuses the key when the teller changes student and picks the same deposit again", async () => {
    const sent: Sent[] = [];
    let n = 0;
    server.use(
      students,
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
      students,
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
      students,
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
      students,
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

  it("opens a scanned card with the card's usual amount and today's total", async () => {
    server.use(
      scanned("active"),
      http.get("*/savings/deposit-suggestions", ({ request }) => {
        const q = new URL(request.url).searchParams;
        return q.get("accountId")
          ? HttpResponse.json({
              postedOn: "2026-12-20",
              items: [{ ...aisyah, suggestedAmount: 12_000, depositedTodayAmount: 3_000 }],
            })
          : HttpResponse.json({ postedOn: "2026-12-20", items: [aisyah] });
      }),
    );
    renderCard();
    await scanCard();
    expect(await screen.findByText("Aisyah Putri", { selector: "strong" })).toBeVisible();
    expect(screen.getByLabelText(m.teller_amount())).toHaveValue("12.000");
    expect(
      screen.getByText(m.teller_deposited_today({ amount: formatRupiah(3_000) }), { exact: false }),
    ).toBeVisible();
  });
});
