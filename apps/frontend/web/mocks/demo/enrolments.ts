import type {
  Enrolment,
  EnrolStudentRequest,
  MoveEnrolmentRequest,
} from "@cendekia/api-client/roster";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";

const path = "*/api/v1/roster/enrolments";
const SECOND_SEMESTER = "2027-01-04";
const units = new Map<string, Enrolment[]>();
function list(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const rows =
    units.get(unit) ??
    demoClassPupils().map(({ classGroupId, studentId, name, nis }): Enrolment => ({
      id: `demo-enrolment-${studentId}`,
      semesterId: "demo-term-1",
      effectiveFrom: "2026-07-13",
      classGroupId,
      studentId,
      studentName: name,
      studentNis: nis,
      studentStatus: "active",
      status: "active",
      version: 1,
    }));
  units.set(unit, rows);
  return rows;
}
const student = {
  id: "demo-student",
  fullName: "Murid Contoh",
  nis: "DEMO-1",
  status: "active",
  gender: "female",
  version: 1,
};
function matches(params: URLSearchParams, name = student.fullName, nis = student.nis) {
  const q = params.get("q")?.toLowerCase() ?? "";
  return [name, nis].some((field) => field.toLowerCase().includes(q));
}
export const demoEnrolments = [
  http.get("*/api/v1/people/students", ({ request }) =>
    HttpResponse.json({ items: matches(new URL(request.url).searchParams) ? [student] : [] }),
  ),
  http.get(path, ({ request }) => {
    const params = new URL(request.url).searchParams;
    return HttpResponse.json({
      items: list(request).filter(
        (row) =>
          matches(params, row.studentName, row.studentNis) &&
          ["classGroupId", "semesterId", "status"].every(
            (key) => !params.has(key) || params.get(key) === row[key as keyof Enrolment],
          ),
      ),
    });
  }),
  http.post(path, async ({ request }) => {
    const input = (await request.json()) as EnrolStudentRequest;
    const rows = list(request);
    if (
      rows.some((row) => row.semesterId === input.semesterId && row.studentId === input.studentId)
    )
      return HttpResponse.json({ type: "student-already-enrolled", status: 409 }, { status: 409 });
    const row: Enrolment = {
      ...input,
      id: crypto.randomUUID(),
      studentName: student.fullName,
      studentNis: student.nis,
      studentStatus: "active",
      status: "active",
      version: 1,
    };
    rows.push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.post("*/api/v1/roster/semesters/:id/continue", ({ request, params }) => {
    const rows = list(request);
    const semesterId = String(params.id);
    const missing = rows.filter(
      (row) =>
        row.semesterId !== semesterId &&
        !rows.some((r) => r.semesterId === semesterId && r.studentId === row.studentId),
    );
    rows.push(
      ...missing.map((row) =>
        Object.assign({}, row, {
          id: crypto.randomUUID(),
          semesterId,
          effectiveFrom: SECOND_SEMESTER,
        }),
      ),
    );
    return HttpResponse.json({ placed: missing.length });
  }),
  http.post(path + "/:id/move", async ({ request, params }) => {
    const row = list(request).find((r) => r.id === params.id);
    if (!row) return HttpResponse.json({ type: "not-found", status: 404 }, { status: 404 });
    const input = (await request.json()) as MoveEnrolmentRequest;
    if (input.effectiveFrom <= row.effectiveFrom)
      return HttpResponse.json({ type: "placement-date-invalid", status: 422 }, { status: 422 });
    Object.assign(row, input, { version: row.version + 1 });
    return HttpResponse.json(row);
  }),
];
