import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import type { UseQueryResult } from "@tanstack/react-query";

import { studentProblem } from "../model/student-status";

/** Moves focus to an element as it appears, for views that replace the one before. */
export const focus = (element: HTMLElement | null) => element?.focus();

/** Stands in for a record: loading, or what went wrong with a retry. */
export function Waiting({
  query,
  explain = studentProblem,
}: {
  query: UseQueryResult;
  explain?: (error: unknown) => string;
}) {
  if (!query.isError) return <output>{m.pupil_loading()}</output>;
  return (
    <div role="alert">
      {explain(query.error)}{" "}
      <Button variant="secondary" onClick={() => void query.refetch()}>
        {m.staff_retry()}
      </Button>
    </div>
  );
}
