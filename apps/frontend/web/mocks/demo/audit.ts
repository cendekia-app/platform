import type { AuditEntry, SensitiveRead } from "@cendekia/api-client/audit";
import { http, HttpResponse } from "msw";

const base = "*/api/v1/audit";
const minute = 60_000;

type Made = Pick<AuditEntry, "action" | "role"> & Partial<AuditEntry>;
const work: Made[] = [
  {
    action: "finance.handover.count",
    role: "treasurer",
    changes: [{ field: "status", old: "open", new: "counted", secret: false }],
  },
  {
    action: "setting.policy.propose",
    role: "operator",
    note: "finance.withdrawal_max_amount",
    changes: [
      { field: "value.amount", old: 200_000, new: 300_000, secret: false },
      { field: "effectiveFrom", new: "2026-08-03", secret: false },
    ],
  },
  { action: "finance.deposit.create", role: "homeroom_teacher" },
  {
    action: "people.student.update",
    role: "operator",
    changes: [{ field: "nik", secret: true }],
  },
  { action: "auth.invitation.create", role: "principal" },
  { action: "finance.day_close.lock", role: "treasurer" },
  { action: "roster.enrolment.move", role: "operator" },
];

/** Synthetic entries, a few minutes apart, newest first. */
function entries(now: number): AuditEntry[] {
  return Array.from({ length: 120 }, (_, index) => ({
    id: `entry-${index}`,
    seq: 120 - index,
    actorKind: "staff",
    changes: [],
    hash: "0".repeat(64),
    occurredAt: new Date(now - index * 47 * minute).toISOString(),
    targetType: "demo.record",
    targetId: `record-${index % 9}`,
    ...work[index % work.length]!,
  }));
}

const opened: Pick<SensitiveRead, "targetType" | "purpose" | "role" | "targetCount">[] = [
  { targetType: "people.student", purpose: "view", role: "operator", targetCount: 1 },
  { targetType: "finance.savings_account", purpose: "print", role: "treasurer", targetCount: 1 },
  { targetType: "finance.report", purpose: "export", role: "principal", targetCount: 214 },
];
const reads = (now: number): SensitiveRead[] =>
  Array.from({ length: 30 }, (_, index) => ({
    id: `read-${index}`,
    actorKind: "staff",
    operation: "getStudent",
    occurredAt: new Date(now - index * 31 * minute).toISOString(),
    ...opened[index % opened.length]!,
  }));

/** One page of the rows a request asks for; the cursor is the last ID of the page before. */
function page<T extends { id: string; occurredAt: string }>(
  request: Request,
  rows: T[],
  keep: (row: T, query: URLSearchParams) => boolean = () => true,
) {
  const query = new URL(request.url).searchParams;
  const day = (row: T) =>
    new Date(Date.parse(row.occurredAt) + 7 * 60 * minute).toISOString().slice(0, 10);
  const found = rows.filter(
    (row) =>
      keep(row, query) &&
      day(row) >= (query.get("from") ?? "") &&
      day(row) <= (query.get("to") ?? "9999"),
  );
  const limit = Number(query.get("limit") ?? 50);
  const start = found.findIndex((row) => row.id === query.get("cursor")) + 1;
  const items = found.slice(start, start + limit);
  const more = start + limit < found.length;
  return HttpResponse.json({ items, nextCursor: more ? items.at(-1)?.id : undefined });
}
const matches = (wanted: string | null, value?: string) => !wanted || wanted === value;

export const demoAuditHandlers = [
  http.get(`${base}/entries`, ({ request }) =>
    page(
      request,
      entries(Date.now()),
      (row, query) =>
        matches(query.get("action"), row.action) && matches(query.get("targetId"), row.targetId),
    ),
  ),
  http.get(`${base}/reads`, ({ request }) => page(request, reads(Date.now()))),
  // The demo has no file storage, so the file is this small text.
  http.post(`${base}/exports`, () =>
    HttpResponse.json(
      { id: "export-1", status: "queued", progress: 0, createdAt: new Date().toISOString() },
      { status: 202 },
    ),
  ),
  http.get(`${base}/exports/:id`, () =>
    HttpResponse.json({
      id: "export-1",
      status: "succeeded",
      progress: 100,
      createdAt: new Date().toISOString(),
      resultUrl: "data:text/csv,waktu%2Cpelaku%2Ckegiatan",
    }),
  ),
  http.get(`${base}/chain-status`, () =>
    HttpResponse.json({
      entryCount: 120,
      lastVerifiedAt: new Date(Date.now() - 7 * 60 * minute).toISOString(),
      breaks: [],
    }),
  ),
];
