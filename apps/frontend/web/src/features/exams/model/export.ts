import type { ExamAnalysis, ExamSitting } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import { levelName } from "./analysis";
import { isAbsent, shown } from "./answers";

/** The answers as `readTable` takes them back: NIS, name and one column per question. */
export const answerTable = ({ paper, items: pupils }: ExamSitting): ExportTable => ({
  header: ["NIS", m.rcd_name(), ...paper.items.map(({ number }) => String(number)), m.exm_mark()],
  rows: pupils.map((pupil) => [
    pupil.nis,
    pupil.name,
    ...paper.items.map((item) => (isAbsent(pupil) ? "" : shown(item, pupil))),
    pupil.absent ? m.exm_absent() : (pupil.mark ?? ""),
  ]),
});

export const analysisTable = ({ items }: ExamAnalysis): ExportTable => ({
  header: [
    m.exm_number(),
    m.exm_earned(),
    m.exm_level(),
    m.exm_separation(),
    m.exm_answers(),
    m.exm_left_blank(),
  ],
  rows: items.map((item) => [
    item.number,
    item.earned,
    levelName(item.level),
    item.separation ?? "",
    item.options.map(({ letter, pupils }) => `${letter} ${pupils}`).join(", "),
    item.blank,
  ]),
});
