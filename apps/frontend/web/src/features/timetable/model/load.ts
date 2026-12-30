import type { TeacherLoad } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

/** The load as a spreadsheet: a row per teacher, class and subject, so that the rows add up to each teacher's week. */
export function loadTable(teachers: readonly TeacherLoad[]) {
  return {
    header: [
      m.tt_teacher(),
      m.tch_class(),
      m.pg_subject(),
      m.ld_group(),
      m.ld_lessons(),
      m.ld_minutes(),
    ],
    rows: teachers.flatMap(({ staffName, parts }) =>
      parts.map((part) => [
        staffName ?? m.tch_gone(),
        part.classGroupName,
        part.subjectName,
        part.groupName ?? "",
        part.lessons,
        part.minutes,
      ]),
    ),
  };
}
