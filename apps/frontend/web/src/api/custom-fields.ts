import {
  type CustomAnswers,
  type BiodataAnswer,
  getGuardianCustomFields,
  getStaffCustomFields,
  getStudentCustomFields,
  saveGuardianCustomFields,
  saveStaffCustomFields,
  saveStudentCustomFields,
} from "@cendekia/api-client/people";

import { uncachedUnit } from "./unit-requests";

export type CustomEntity = "student" | "guardian" | "staff";

const calls = {
  student: { read: getStudentCustomFields, save: saveStudentCustomFields },
  guardian: { read: getGuardianCustomFields, save: saveGuardianCustomFields },
  staff: { read: getStaffCustomFields, save: saveStaffCustomFields },
};

/** The fields the school added to a record, with what it holds. The read is audited. */
export async function customFields(
  unit: string,
  entity: CustomEntity,
  id: string,
): Promise<CustomAnswers> {
  const result = await calls[entity].read(id, uncachedUnit(unit));
  if (result.status !== 200) throw new Error("customFields");
  return result.data;
}

export async function saveCustomFields(
  unit: string,
  entity: CustomEntity,
  id: string,
  version: number,
  answers: BiodataAnswer[],
): Promise<CustomAnswers> {
  const result = await calls[entity].save(
    id,
    { customFields: answers },
    uncachedUnit(unit, version),
  );
  if (result.status !== 200) throw new Error("saveCustomFields");
  return result.data;
}
