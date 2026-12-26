import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { IssueSheet } from "./issue-sheet";

const base = "*/api/v1/finance";
const plan = {
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b01",
  schoolYearId: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b02",
  kind: "spp",
  feeCode: "spp",
  title: "SPP bulanan",
  amount: 300_000,
  status: "published",
  schedule: { opensOn: "2026-07-01", closesOn: "2027-06-30", eligibilityDay: 1, dueDay: 10 },
  version: 2,
};
const runAt = (issuedCount: number, version: number, status = "paused") => ({
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b03",
  feePlanId: plan.id,
  occurrence: "2026-12",
  status,
  totalChunks: 3,
  completedChunks: version,
  totalEligibleCount: 450,
  issuedCount,
  skippedCount: 0,
  billedAmount: issuedCount * 300_000,
  postedOn: "2026-12-10",
  version,
});
const preview = (left: number, openRun?: ReturnType<typeof runAt>) => ({
  previewId: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b04",
  previewDigest: "a".repeat(43),
  expiresAt: "2026-12-10T03:00:00Z",
  eligibleOn: "2026-12-01",
  dueOn: "2026-12-10",
  ready: left > 0,
  totalEligibleCount: left,
  alreadyBilledCount: 0,
  notEligibleCount: 0,
  processingRefusedCount: 0,
  totalNetAmount: left * 300_000,
  chunkCount: 3,
  rows: [],
  openRun,
});

type Step = () => Response;
/** Serves one answer per resume call and keeps what each call sent. */
function open(steps: Step[], previews = [preview(450)]) {
  const sent: { key: string | null; version: string | null; body: unknown }[] = [];
  const issued = vi.fn<() => void>();
  let looked = 0;
  server.use(
    http.get(`${base}/fee-plans`, () => HttpResponse.json({ items: [plan] })),
    http.post(`${base}/fee-bill-runs/preview`, () =>
      HttpResponse.json(previews[Math.min(looked++, previews.length - 1)]),
    ),
    http.post(`${base}/fee-bill-runs`, () => {
      issued();
      return HttpResponse.json(runAt(200, 1), { status: 202 });
    }),
    http.post(`${base}/fee-bill-runs/:id/resume`, async ({ request }) => {
      sent.push({
        key: request.headers.get("Idempotency-Key"),
        version: request.headers.get("If-Match"),
        body: await request.json(),
      });
      return steps[sent.length - 1]?.() ?? HttpResponse.error();
    }),
  );
  const onIssued = vi.fn<() => void>();
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <IssueSheet unit="unit" onIssued={onIssued} onClose={vi.fn<() => void>()} />
    </QueryClientProvider>,
  );
  return { sent, issued, onIssued };
}
async function press(name: string) {
  const button = await screen.findByRole("button", { name });
  await vi.waitFor(() => expect(button).toBeEnabled());
  fireEvent.click(button);
}
const ok = (run: ReturnType<typeof runAt>) => () => HttpResponse.json(run);

describe("issuing bills for a whole school", () => {
  it("carries on by itself until every pupil is billed", async () => {
    const { sent, onIssued } = open([ok(runAt(400, 2)), ok(runAt(450, 3, "completed"))]);
    await press(m.fee_run_check());
    await press(m.fee_run_submit({ count: 450 }));
    await vi.waitFor(() => expect(onIssued).toHaveBeenCalledOnce());
    expect(sent.map(({ version }) => version)).toEqual(['"1"', '"2"']);
    expect(new Set(sent.map(({ key }) => key)).size).toBe(2);
  });

  it("retries a lost step with the same key, so nobody is billed twice", async () => {
    const { sent, onIssued } = open([
      () => HttpResponse.error(),
      ok(runAt(400, 2)),
      ok(runAt(450, 3, "completed")),
    ]);
    await press(m.fee_run_check());
    await press(m.fee_run_submit({ count: 450 }));
    expect(await screen.findByText(m.fee_run_paused())).toBeVisible();
    expect(screen.getByText(m.fee_run_working({ done: 200, total: 450 }))).toBeVisible();
    await press(m.fee_run_resume());
    await vi.waitFor(() => expect(onIssued).toHaveBeenCalledOnce());
    expect(sent[1]?.key).toBe(sent[0]?.key);
  });

  it("asks for fewer classes when a fresh selection would exceed the run limit", async () => {
    const title =
      "Jumlah tagihan dalam satu penerbitan melebihi 2.000. Pilih lebih sedikit kelas lalu periksa lagi";
    const { sent, issued, onIssued } = open(
      [
        () =>
          HttpResponse.json(
            { type: "https://cendekia.app/problems/bill-run-too-large", title, status: 409 },
            { status: 409, headers: { "Content-Type": "application/problem+json" } },
          ),
      ],
      [preview(1951, runAt(50, 1))],
    );
    await press(m.fee_run_check());
    await press(m.fee_run_submit({ count: 1951 }));
    expect(await screen.findByText(title)).toBeVisible();
    expect(screen.getByRole("button", { name: m.fee_run_check() })).toBeEnabled();
    expect(sent).toHaveLength(1);
    expect(issued).not.toHaveBeenCalled();
    expect(onIssued).not.toHaveBeenCalled();
  });

  it("asks for a new check when the data changed, then bills only what is left", async () => {
    const title = "Data berubah sejak diperiksa. Periksa lagi sebelum melanjutkan";
    const { sent, issued, onIssued } = open(
      [
        () =>
          HttpResponse.json(
            { type: "https://cendekia.app/problems/preview-stale", title, status: 409 },
            { status: 409, headers: { "Content-Type": "application/problem+json" } },
          ),
        ok(runAt(449, 2, "completed")),
      ],
      [preview(450), preview(249, runAt(200, 1))],
    );
    await press(m.fee_run_check());
    await press(m.fee_run_submit({ count: 450 }));
    expect(await screen.findByText(title)).toBeVisible();
    await press(m.fee_run_check());
    expect(await screen.findByText(m.fee_run_open({ done: 200, total: 450 }))).toBeVisible();
    await press(m.fee_run_submit({ count: 249 }));
    await vi.waitFor(() => expect(onIssued).toHaveBeenCalledOnce());
    expect(issued).toHaveBeenCalledOnce();
    expect(sent[1]?.body).toEqual({
      previewId: preview(249).previewId,
      previewDigest: preview(249).previewDigest,
    });
  });
});
