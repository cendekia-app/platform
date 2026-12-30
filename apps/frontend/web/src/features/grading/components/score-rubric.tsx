import type { Gradebook } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";

import { RubricPickDialog } from "~/components/rubric/rubric-pick-dialog";
import { RubricScoreDialog } from "~/components/rubric/rubric-score-dialog";

import { gradingApi } from "../hooks/grading-api";
import { markOf } from "../model/scores";

/** One cell of a column with a rubric. */
export type Judging = { studentId: string; assessmentId: string };

type Props = {
  unit: string;
  book: Gradebook;
  onSaved: (book: Gradebook) => void;
  onClose: () => void;
};

/** Puts a rubric on a column the teacher types themselves. A score there is out of 100. */
export function ColumnRubric({ unit, book, onSaved, onClose }: Props) {
  return (
    <RubricPickDialog
      unit={unit}
      targets={book.plan
        .filter(({ sourced }) => !sourced)
        .map(({ id, title, rubric }) => ({
          value: id,
          label: title,
          worth: 100,
          criteria: rubric,
        }))}
      send={(assessment, rubric) => gradingApi.setRubric(unit, book, assessment, rubric)}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}

export function JudgeCell({ unit, book, cell, onSaved, onClose }: Props & { cell: Judging }) {
  const pupil = book.items.find(({ studentId }) => studentId === cell.studentId);
  const assessment = book.plan.find(({ id }) => id === cell.assessmentId);
  if (!pupil || !assessment?.rubric) return null;
  const mark = markOf(pupil, assessment.id);
  return (
    <RubricScoreDialog
      title={m.grd_cell({ title: assessment.title, name: pupil.name })}
      criteria={assessment.rubric}
      chosen={mark?.levels}
      send={(levels) =>
        gradingApi.saveScores(unit, book, {
          scores: [
            {
              ...cell,
              // Without levels and without a score the cell is emptied, remedial score and all.
              ...(levels
                ? { levels, ...(mark?.remedial === undefined ? {} : { remedial: mark.remedial }) }
                : {}),
            },
          ],
          descriptions: [],
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
