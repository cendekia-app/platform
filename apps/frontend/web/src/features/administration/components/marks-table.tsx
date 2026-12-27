import type { Graduate } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList } from "@cendekia/ui/components/data-list";

import { useCellKeys } from "~/hooks/use-cell-keys";

import type { Entry } from "../hooks/use-graduate-drafts";
import { decisionText, missingText } from "../model/graduation";
import { averageNow, decisionOf, markText, showMark } from "../model/marks";
import { DecisionField, MarkField } from "./mark-fields";

export type MarksProps = {
  subjects: readonly string[];
  pupils: readonly Graduate[];
  entry: Entry;
  editable: boolean;
  /** Opens the form for what a pupil's own record lacks, for those who may change it. */
  onComplete?: (one: Graduate) => void;
};

const averageText = (one: Graduate, { subjects, entry }: MarksProps) => {
  const average = averageNow(one, subjects.length, entry.drafts[one.pupil.id]);
  return average === undefined ? "–" : showMark(average);
};

/** What the pupil's own record lacks. Decisions and marks are missing in plain sight. */
export const recordLacks = (one: Graduate) =>
  missingText({
    ...one,
    missing: one.missing.filter((what) => what === "nisn" || what === "birth"),
  });

export const DecisionBadge = ({ graduated }: { graduated: boolean | undefined }) => (
  <Badge tone={graduated === undefined ? "warning" : graduated ? "success" : "neutral"}>
    {decisionText(graduated)}
  </Badge>
);

/** Every decision and mark. Enter and the arrow keys move between marks, as in a spreadsheet. */
export function MarksTable(props: MarksProps) {
  const { subjects, pupils, entry, editable, onComplete } = props;
  const { table, move } = useCellKeys(pupils.length, subjects.length);
  return (
    <section aria-label={m.ofc_marks()} className="overflow-x-auto">
      <table ref={table} className="w-full border-separate border-spacing-0 text-sm">
        <thead>
          <tr className="text-xs text-muted-foreground *:border-b *:px-3 *:py-2.5 *:align-bottom *:font-medium">
            <th scope="col" className="sticky left-0 z-10 min-w-52 bg-card text-left">
              {m.aff_pupil()}
            </th>
            <th scope="col" className="w-40 min-w-40 text-left">
              {m.ofc_decision()}
            </th>
            {subjects.map((name) => (
              <th key={name} scope="col" className="w-28 min-w-24 text-center">
                <span className="line-clamp-2">{name}</span>
              </th>
            ))}
            <th scope="col" className="w-28 min-w-24 text-center">
              {m.ofc_average()}
            </th>
          </tr>
        </thead>
        <tbody>
          {pupils.map((one, row) => {
            const lacks = recordLacks(one);
            const draft = entry.drafts[one.pupil.id];
            return (
              <tr key={one.pupil.id} className="*:border-b *:px-3 *:py-1.5 last:*:border-b-0">
                <th scope="row" className="sticky left-0 z-10 bg-card text-left font-medium">
                  {one.pupil.name}
                  {lacks &&
                    (onComplete ? (
                      <button
                        type="button"
                        className="-mx-1.5 block rounded-sm px-1.5 text-left font-normal text-warning-ink underline outline-none focus-visible:shadow-focus pointer-coarse:min-h-11"
                        onClick={() => onComplete(one)}
                      >
                        {lacks}
                      </button>
                    ) : (
                      <span className="block font-normal text-warning-ink">{lacks}</span>
                    ))}
                </th>
                <td>
                  {editable ? (
                    <DecisionField one={one} entry={entry} />
                  ) : (
                    <DecisionBadge graduated={one.graduated} />
                  )}
                </td>
                {subjects.map((subject, column) => (
                  <td key={subject} className="text-center tabular">
                    {editable ? (
                      <MarkField
                        {...{ one, column, subject, entry }}
                        className="w-20"
                        cell={`${row}:${column}`}
                        onKeyDown={move}
                      />
                    ) : (
                      markText(one, column, draft) || "–"
                    )}
                  </td>
                ))}
                <td className="text-center text-base font-semibold tabular">
                  {averageText(one, props)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </section>
  );
}

/** The same pupils on a phone, where one pupil opens at a time. */
export function MarksList({ onOpen, ...props }: MarksProps & { onOpen: (index: number) => void }) {
  return (
    <DataList
      columns={[
        { label: m.aff_pupil(), main: true },
        { label: m.ofc_average(), width: "w-16", align: "right", strong: true },
      ]}
      rows={props.pupils.map((one, index) => {
        const lacks = recordLacks(one);
        return {
          key: one.pupil.id,
          onClick: () => onOpen(index),
          cells: [
            <span key="name" className="flex min-w-0 flex-col items-start gap-1">
              {one.pupil.name}
              <DecisionBadge graduated={decisionOf(one, props.entry.drafts[one.pupil.id])} />
              {lacks && <span className="font-normal text-warning-ink">{lacks}</span>}
            </span>,
            averageText(one, props),
          ],
        };
      })}
    />
  );
}
