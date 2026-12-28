import type {
  AcceptTransferRequest,
  CreateStudentRequest,
  GraduateRequest,
  IncomingTransfer,
  ReinstateRequest,
  StatusEntry,
  Student,
  StudentStatus,
  TransferOutRequest,
  UpdateStudentRequest,
  WithdrawRequest,
} from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { http, HttpResponse } from "msw";

const path = "*/api/v1/people/students";
const units = new Map<string, Student[]>();
const entries = new Map<string, StatusEntry[]>();
const offers = new Map<string, IncomingTransfer[]>();
/** Synthetic sibling units of the demo foundation. */
const siblings = [
  { id: "demo-unit-mts", name: "MTs Contoh" },
  { id: "demo-unit-mi", name: "MI Contoh" },
];

function student({
  fullName,
  birthDate,
  gender,
  nis,
  address,
  birthPlace,
}: CreateStudentRequest): Student {
  return {
    id: crypto.randomUUID(),
    fullName,
    birthDate,
    gender,
    nis,
    address,
    birthPlace,
    nikMasked: "************0001",
    status: "active",
    statusSince: "2026-01-01",
    createdAt: new Date().toISOString(),
    version: 1,
  };
}
export function directory(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let rows = units.get(unit);
  if (!rows) {
    rows = [
      student({
        fullName: "Murid Contoh",
        gender: "female",
        birthDate: "2016-04-02",
        nis: "24001",
        admission: { kind: "new" },
      }),
    ];
    units.set(unit, rows);
  }
  return rows;
}
function incoming(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let rows = offers.get(unit);
  if (!rows) {
    rows = [
      {
        id: "demo-offer",
        sourceUnitId: "demo-unit-mi",
        status: "pending",
        effectiveOn: "2027-01-15",
        createdAt: "2027-01-12T03:00:00Z",
        expiresAt: "2027-02-11T03:00:00Z",
        studentName: "Murid Pindahan",
        studentBirthDate: "2014-08-17",
        studentNisn: "0140000001",
        guardianCount: 2,
        version: 1,
      },
    ];
    offers.set(unit, rows);
  }
  return rows;
}
function history(row: Student) {
  const seen = entries.get(row.id) ?? [
    {
      id: row.id + "-registered",
      event: "registered",
      toStatus: "active",
      effectiveOn: "2026-01-01",
      createdAt: row.createdAt,
    },
  ];
  entries.set(row.id, seen);
  return seen;
}
/** Applies one status change the way the server does: refuse a stale version, append an entry, keep the old ones. */
type Change = Partial<TransferOutRequest & WithdrawRequest & GraduateRequest & ReinstateRequest>;
function change(
  action: string,
  event: StatusEntry["event"],
  status: StudentStatus,
  extra: (body: Change) => Partial<StatusEntry>,
) {
  return http.post(path + "/:id/" + action, async ({ request, params }) => {
    const row = directory(request).find((r) => r.id === params.id);
    if (!row) return problem("not-found", 404);
    if (request.headers.get("If-Match") !== '"' + row.version + '"')
      return problem("version-conflict", 412);
    if ((status === "active") === (row.status === "active"))
      return problem(status === "active" ? "student-not-reinstatable" : "student-read-only", 409);
    const body = (await request.json()) as Change;
    const effectiveOn = body.effectiveOn ?? new Date().toISOString().slice(0, 10);
    history(row).unshift({
      id: crypto.randomUUID(),
      event,
      fromStatus: row.status,
      toStatus: status,
      effectiveOn,
      createdAt: new Date().toISOString(),
      ...extra(body),
    });
    Object.assign(row, { status, statusSince: effectiveOn, version: row.version + 1 });
    return HttpResponse.json(row);
  });
}
const titles: Record<string, () => string> = {
  "possible-duplicate": m.pupil_review,
  "version-conflict": m.pupil_conflict,
  "duplicate-nis": m.pupil_dup_nis,
};
function problem(code: string, status: number, candidateIds?: string[]) {
  return HttpResponse.json(
    {
      type: "https://cendekia.app/problems/" + code,
      title: titles[code]?.() ?? m.pupil_error(),
      status,
      candidateIds,
    },
    { status },
  );
}
export const demoStudentHandlers = [
  http.get(path, ({ request }) => {
    const params = new URL(request.url).searchParams;
    const q = params.get("q")?.toLowerCase() ?? "";
    const start = Number(params.get("cursor"));
    const end = start + Number(params.get("limit") ?? 20);
    const rows = directory(request).filter(
      (row) =>
        row.status === (params.get("status") ?? "active") &&
        (row.fullName.toLowerCase().includes(q) || row.nis?.startsWith(q)),
    );
    const items = rows.slice(start, end).map(({ id, fullName, gender, nis, status, version }) => ({
      id,
      fullName,
      gender,
      nis,
      status,
      version,
    }));
    return HttpResponse.json({ items, nextCursor: end < rows.length ? String(end) : undefined });
  }),
  http.get(path + "/:id", ({ request, params }) => {
    const row = directory(request).find((r) => r.id === params.id);
    return row ? HttpResponse.json(row) : problem("not-found", 404);
  }),
  http.get("*/api/v1/roster/students/:id/class-history", ({ request, params }) =>
    HttpResponse.json({
      items:
        directory(request)[0]?.id === params.id
          ? [
              {
                classGroupId: "demo-class-4a",
                classGroupName: "4A",
                effectiveFrom: "2026-07-01",
                enrolmentId: "demo-enrolment",
                schoolYearName: "2026/2027",
                semesterNumber: 1,
              },
              {
                classGroupId: "demo-class-3a",
                classGroupName: "3A",
                effectiveFrom: "2026-01-05",
                effectiveTo: "2026-06-30",
                enrolmentId: "demo-enrolment-old",
                schoolYearName: "2025/2026",
                semesterNumber: 2,
              },
            ]
          : [],
    }),
  ),
  http.get(path + "/:id/nik", ({ request, params }) =>
    directory(request).some((r) => r.id === params.id)
      ? HttpResponse.json({ nik: "3201010101010001" })
      : problem("not-found", 404),
  ),
  http.get(path + "/:id/status-history", ({ request, params }) => {
    const row = directory(request).find((r) => r.id === params.id);
    return row ? HttpResponse.json({ items: history(row) }) : problem("not-found", 404);
  }),
  http.get("*/api/v1/people/transfer-units", () => HttpResponse.json({ items: siblings })),
  change("transfer-out", "transferred_out", "transferred_out", ({ destination, note }) => ({
    note,
    destinationSchoolName:
      destination?.kind === "other_school"
        ? destination.schoolName
        : siblings.find((s) => s.id === destination?.unitId)?.name,
  })),
  change("graduate", "graduated", "graduated", () => ({})),
  change("withdraw", "withdrawn", "withdrawn", ({ reason, note }) => ({
    withdrawalReason: reason,
    note,
  })),
  change("reinstate", "reinstated", "active", ({ reason }) => ({ note: reason })),
  http.get("*/api/v1/people/incoming-transfers", ({ request }) => {
    const status = new URL(request.url).searchParams.get("status") ?? "pending";
    return HttpResponse.json({ items: incoming(request).filter((row) => row.status === status) });
  }),
  http.get("*/api/v1/people/incoming-transfers/:id", ({ request, params }) => {
    const row = incoming(request).find((r) => r.id === params.id);
    return row ? HttpResponse.json(row) : problem("not-found", 404);
  }),
  http.post("*/api/v1/people/incoming-transfers/:id/:action", async ({ request, params }) => {
    const row = incoming(request).find((r) => r.id === params.id);
    if (row?.status !== "pending") return problem("transfer-not-pending", 409);
    const { id, sourceUnitId, effectiveOn, createdAt, expiresAt, studentName, version } = row;
    const accepted = params.action === "accept";
    if (accepted) {
      const { nis } = (await request.json()) as AcceptTransferRequest;
      directory(request).push(
        student({
          fullName: studentName ?? "",
          birthDate: row.studentBirthDate ?? "",
          gender: "male",
          nis,
          admission: { kind: "transfer_in", originSchoolName: "MI Contoh" },
        }),
      );
    }
    const rows = incoming(request);
    rows[rows.indexOf(row)] = {
      id,
      sourceUnitId,
      effectiveOn,
      createdAt,
      expiresAt,
      status: accepted ? "accepted" : "declined",
      version: version + 1,
    };
    return HttpResponse.json({ id }, { status: accepted ? 201 : 200 });
  }),
  http.post(path, async ({ request }) => {
    if (!request.headers.get("Idempotency-Key")) return problem("validation-failed", 422);
    const body = (await request.json()) as CreateStudentRequest;
    const rows = directory(request);
    if (body.nis && rows.some((row) => row.nis === body.nis)) return problem("duplicate-nis", 409);
    const matches = rows.filter(
      (row) =>
        row.fullName.toLowerCase() === body.fullName.toLowerCase() &&
        row.birthDate === body.birthDate,
    );
    if (matches.length && !body.acknowledgePossibleDuplicate)
      return problem(
        "possible-duplicate",
        422,
        matches.slice(0, 5).map((row) => row.id),
      );
    const row = student(body);
    rows.push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.patch(path + "/:id", async ({ request, params }) => {
    const rows = directory(request);
    const row = rows.find((r) => r.id === params.id);
    if (!row) return problem("not-found", 404);
    if (request.headers.get("If-Match") !== '"' + row.version + '"')
      return problem("version-conflict", 412);
    const body = (await request.json()) as UpdateStudentRequest;
    if (body.nis && rows.some((r) => r !== row && r.nis === body.nis))
      return problem("duplicate-nis", 409);
    for (const field of [
      "fullName",
      "gender",
      "birthDate",
      "birthPlace",
      "address",
      "nis",
    ] as const) {
      if (field in body) Object.assign(row, { [field]: body[field] ?? undefined });
    }
    row.version++;
    return HttpResponse.json(row);
  }),
];
