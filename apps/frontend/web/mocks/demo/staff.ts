import type {
  CreateStaffAssignmentRequest,
  CreateStaffRequest,
  FirstAssignment,
  StaffAssignment,
  StaffMatchRequest,
} from "@cendekia/api-client/people";
import { http, HttpResponse } from "msw";

const path = "*/api/v1/people/staff";
const tasks = path + "-assignments";
function assignment(staffId: string, { position, startsOn }: FirstAssignment): StaffAssignment {
  return { staffId, id: crypto.randomUUID(), position, startsOn, version: 1 };
}
function seed() {
  return ["Rina", "Dedi"].map((fullName, index) => {
    const id = "demo-" + fullName.toLowerCase();
    return {
      id,
      fullName,
      gender: index ? "male" : "female",
      version: 1,
      assignments: [assignment(id, { position: "teacher", startsOn: "2026-07-01" })],
    };
  });
}
const units = new Map<string, ReturnType<typeof seed>>();
function directory(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const rows = units.get(unit) ?? seed();
  units.set(unit, rows);
  return rows;
}
const tokens = new Map<string, { expires: number; rows: ReturnType<typeof seed> }>();
const problem = (type: string, status = 409) =>
  HttpResponse.json({ type, title: type, status }, { status });
const active = (a: StaffAssignment) => !a.endsOn;
export const demoStaffHandlers = [
  http.get(path, ({ request }) =>
    HttpResponse.json({
      items: directory(request).map(({ assignments, id, fullName, gender, version }) => ({
        id,
        fullName,
        gender,
        version,
        positions: assignments.filter(active).map((a) => a.position),
      })),
    }),
  ),
  http.get(path + "/:id", ({ request, params }) =>
    HttpResponse.json(directory(request).find((row) => row.id === params.id) ?? null),
  ),
  http.post(path, async ({ request }) => {
    const {
      fullName,
      gender,
      assignment: first,
      nuptk,
    } = (await request.json()) as CreateStaffRequest;
    if (nuptk === "9999999999999999") return problem("staff-exists");
    const id = crypto.randomUUID();
    const row = { id, fullName, gender, version: 1, assignments: [assignment(id, first)] };
    directory(request).push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.post(path + "/match", async ({ request }) => {
    const body = (await request.json()) as StaffMatchRequest;
    if (body.nuptk !== "9999999999999999") return problem("no-staff-match", 404);
    const matchToken = crypto.randomUUID();
    tokens.set(matchToken, { expires: Date.now() + 900000, rows: directory(request) });
    return HttpResponse.json({ matchToken, maskedName: "S*** P****" });
  }),
  http.post(tasks, async ({ request }) => {
    const body = (await request.json()) as CreateStaffAssignmentRequest;
    const rows = directory(request);
    if (body.matchToken) {
      const token = tokens.get(body.matchToken);
      if (token?.rows !== rows || token.expires < Date.now())
        return problem("match-token-invalid", 422);
      if (!rows.some((r) => r.id === "demo-sari"))
        rows.push({
          id: "demo-sari",
          fullName: "Sari Putri",
          gender: "female",
          version: 1,
          assignments: [],
        });
    }
    const row = rows.find((r) => r.id === (body.matchToken ? "demo-sari" : body.staffId));
    if (!row) return problem("not-found", 404);
    if (row.assignments.some((a) => active(a) && a.position === body.position))
      return problem("assignment-exists");
    const next = assignment(row.id, body);
    row.assignments.push(next);
    if (body.matchToken) tokens.delete(body.matchToken);
    return HttpResponse.json(next, { status: 201 });
  }),
  http.patch(tasks + "/:id", (context) => edit(context)),
  http.post(tasks + "/:id/end", (context) => edit(context)),
];
async function edit({ request, params }: { request: Request; params: Record<string, unknown> }) {
  const target = directory(request)
    .flatMap((r) => r.assignments)
    .find((a) => a.id === params.id);
  if (!target) return problem("not-found", 404);
  if (request.headers.get("If-Match") !== '"' + target.version + '"')
    return problem("version-conflict", 412);
  const body = (await request.json()) as Partial<StaffAssignment>;
  if (body.position) target.position = body.position;
  if (body.endsOn) target.endsOn = body.endsOn;
  target.version++;
  return HttpResponse.json(target);
}
