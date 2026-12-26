import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

import { errorMessage, isClientError } from "~/api/errors";

import type { Scores } from "../hooks/use-scores";

/** What is not saved yet and the one way to keep it; it stays in reach while the class scrolls. */
export function SaveBar({ scores }: { scores: Scores }) {
  const { changes, invalid, failure, stale, saving } = scores;
  return (
    <div className="sticky bottom-0 z-20 mt-auto flex flex-wrap items-center gap-3 rounded-xl bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] shadow-overlay sm:px-5">
      <div className="min-w-48 flex-1 text-sm">
        <output className="block font-medium tabular">
          {m.grd_unsaved({ count: formatNumber(changes) })}
        </output>
        {(invalid > 0 || failure) && (
          <p role="alert" className="text-destructive-ink">
            {invalid > 0
              ? m.grd_invalid({ count: formatNumber(invalid) })
              : stale
                ? m.grd_conflict()
                : isClientError(failure)
                  ? errorMessage(failure)
                  : m.fee_unconfirmed()}
          </p>
        )}
      </div>
      <div className="flex gap-2 *:flex-1 max-sm:w-full">
        <Button disabled={saving} onClick={scores.undo}>
          {m.grd_undo()}
        </Button>
        <Button variant="primary" loading={saving} disabled={invalid > 0} onClick={scores.save}>
          {m.grd_save()}
        </Button>
      </div>
    </div>
  );
}
