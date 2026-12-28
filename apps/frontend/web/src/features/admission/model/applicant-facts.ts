import type { Application, Intake, OwnApplication } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

import { plainDay } from "~/lib/day-text";

import { waveName } from "./intake";

export type Applicant = {
  number: number;
  name: string;
  birthDate?: string | undefined;
  wave: string;
  grade: string;
  /** Of the wave, so of every sheet about the child. */
  language: Intake["language"];
};

/** The child as the office prints it. */
export const deskApplicant = (row: Application, wave: Intake): Applicant => ({
  number: row.number,
  name: row.name,
  birthDate: row.birthDate,
  wave: waveName(wave),
  grade: wave.gradeLevelName,
  language: wave.language,
});

/** The child as its family prints it, once the office took the form in and gave it a number. */
export const ownApplicant = ({ number, child, wave, schoolName }: OwnApplication) =>
  number === undefined
    ? undefined
    : {
        school: { name: schoolName, number: "", address: "" },
        number,
        name: child.name,
        birthDate: child.birthDate,
        wave: waveName(wave),
        grade: wave.gradeLevel,
        language: wave.language,
      };

/** Who a printed sheet is about. */
export const applicantFacts = ({ number, name, birthDate, wave, grade }: Applicant) => [
  { label: m.adm_number_label(), value: String(number) },
  { label: m.adm_child(), value: name },
  ...(birthDate ? [{ label: m.pupil_birthday(), value: plainDay(birthDate) }] : []),
  { label: m.adm_wave(), value: wave },
  { label: m.adm_grade(), value: grade },
];
