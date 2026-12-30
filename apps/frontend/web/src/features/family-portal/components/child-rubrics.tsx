import type { ChildRubricResults } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { RowsIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { RubricLevels } from "~/components/rubric/rubric-levels";

import { childRubricsQuery } from "../hooks/child-api";
import type { Part } from "../model/part";
import { PartCard } from "./part-card";
import { ReaderRow } from "./reader-row";

/** The levels of grade book columns scored with a rubric, as published with the report cards (spec 0096 FR-008). */
export function ChildRubrics({ child }: { child: string }) {
  const query = useQuery({
    ...childRubricsQuery(child),
    select: (part): Part<ChildRubricResults> =>
      "absent" in part || part.items.length ? part : { absent: "" },
  });
  return (
    <PartCard title={m.rub_results()} icon={<RowsIcon />} query={query} only>
      {({ items }) => (
        <ul className="divide-y divide-border">
          {items.map((one) => (
            <ReaderRow
              key={one.assessmentId}
              title={one.title}
              about={`${one.subject} · ${m.grd_semester_name({ number: one.semester, year: one.schoolYear })}`}
            >
              <RubricLevels criteria={one.criteria} />
            </ReaderRow>
          ))}
        </ul>
      )}
    </PartCard>
  );
}
