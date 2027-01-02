import {
  listStudents,
  getStudent,
  createStudent,
  updateStudent,
  type Student,
  type StudentStatus,
} from "@cendekia/api-client/people";
import { listStudentClassHistory } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";

import { hasValue } from "~/lib/has-value";

import { changes, creation, type Fields } from "../model/student-form";

const scope = (unit: string) => ({ "X-Unit-ID": unit });
export async function students(
  unit: string,
  search: string,
  status: StudentStatus,
  cursor?: string,
) {
  const response = await listStudents(
    { q: search || undefined, status, cursor, limit: 20 },
    { headers: scope(unit), cache: "no-store" },
  );
  if (response.status !== 200) throw new Error("listStudents");
  return response.data;
}
export async function read(unit: string, id: string) {
  const response = await getStudent(id, { headers: scope(unit), cache: "no-store" });
  if (response.status !== 200) throw new Error("getStudent");
  return response.data;
}
async function currentClass(unit: string, id: string, cursor?: string): Promise<string> {
  const today = formatIsoDate(new Date());

  const response = await listStudentClassHistory(
    id,
    { limit: 10, cursor },
    { headers: scope(unit), cache: "no-store" },
  );
  if (response.status !== 200) throw new Error("listStudentClassHistory");
  const row = response.data.items.find((r) => r.effectiveFrom <= today);
  if (row) return !row.effectiveTo || row.effectiveTo >= today ? row.classGroupName : "—";
  const next = response.data.nextCursor;
  return next ? currentClass(unit, id, next) : "—";
}
export async function candidate(unit: string, id: string, classes: boolean) {
  const { fullName, nis } = await read(unit, id);
  const group = classes ? await currentClass(unit, id).catch(() => undefined) : undefined;
  return { fullName, nis, group };
}
export async function save(
  unit: string,
  fields: Fields,
  key: string,
  ack: boolean,
  data?: Student,
) {
  if (data) {
    const patch = changes(fields, data);
    if (!hasValue(patch)) return;
    const response = await updateStudent(data.id, patch, {
      headers: { ...scope(unit), "If-Match": '"' + data.version + '"' },
    });
    if (response.status !== 200) throw new Error("updateStudent");
  } else {
    const response = await createStudent(creation(fields, ack), {
      headers: { ...scope(unit), "Idempotency-Key": key },
    });
    if (response.status !== 201) throw new Error("createStudent");
  }
}
