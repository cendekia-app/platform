import type {
  CreateStudentRequest,
  Student,
  UpdateStudentRequest,
} from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { http, HttpResponse } from "msw";

const path = "*/api/v1/people/students";
const units = new Map<string, Student[]>();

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
    status: "active",
    statusSince: "2026-01-01",
    createdAt: new Date().toISOString(),
    version: 1,
  };
}
function directory(request: Request) {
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
      (row) => row.fullName.toLowerCase().includes(q) || row.nis?.startsWith(q),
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
          ? [{ classGroupName: "4A", effectiveFrom: "2026-07-01" }]
          : [],
    }),
  ),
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
