import type { CardContent } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";

import { Arabic } from "~/components/documents/paper";

import { diniyahGroups } from "../model/report";

/** The marks of an MDT report book: a score, its letter and how the class did (spec 0062 FR-009). */
export const DiniyahScores = ({ content: c }: { content: CardContent }) => (
  <div>
    <table>
      <thead>
        <tr>
          <th className="w-[8mm]">{m.rcd_no()}</th>
          <th>{m.rcd_subject()}</th>
          <th className="w-[24mm]">{m.mdt_score()}</th>
          <th className="w-[20mm]">{m.mdt_letter()}</th>
          <th className="w-[30mm]">{m.mdt_average()}</th>
        </tr>
      </thead>
      {diniyahGroups(c.subjects).map(({ name, subjects }) => (
        <tbody key={name}>
          <tr className="break-inside-avoid break-after-avoid">
            <th colSpan={5} scope="rowgroup">
              {name}
            </th>
          </tr>
          {subjects.map((subject, index) => (
            <tr key={subject.name} className="break-inside-avoid">
              <td className="text-center">{index + 1}</td>
              <td>
                <span className="flex items-baseline justify-between gap-3">
                  {subject.name}
                  {subject.nameArabic && <Arabic>{subject.nameArabic}</Arabic>}
                </span>
              </td>
              <td className="text-center">{subject.score ?? "–"}</td>
              <td className="text-center">{subject.letter ?? "–"}</td>
              <td className="text-center">{subject.classAverage ?? "–"}</td>
            </tr>
          ))}
        </tbody>
      ))}
    </table>
    <p className="mt-1">{m.mdt_letter_legend()}</p>
  </div>
);
