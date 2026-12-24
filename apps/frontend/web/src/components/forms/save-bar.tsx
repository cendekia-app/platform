import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

import { errorMessage, isClientError } from "~/api/errors";

/** Typed work of one page that is still to save. */
export type Unsaved = {
  changes: number;
  /** What must be corrected first. */
  invalid?: string;
  failure: Error | null;
  /** Someone else saved since this page was read; the newest data is loading. */
  stale: boolean;
  saving: boolean;
  undo: () => void;
  save: () => void;
};

/** What is not saved yet and the one way to keep it; it stays in reach while the class scrolls. */
export function SaveBar({ work, action }: { work: Unsaved; action: string }) {
  const { changes, invalid, failure, stale, saving, undo, save } = work;
  return (
    <div className="sticky bottom-0 z-20 mt-auto flex flex-wrap items-center gap-3 rounded-xl bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] shadow-overlay sm:px-5">
      <div className="min-w-48 flex-1 text-sm">
        <output className="block font-medium tabular">
          {m.grd_unsaved({ count: formatNumber(changes) })}
        </output>
        {(invalid || failure) && (
          <p role="alert" className="text-destructive-ink">
            {invalid ?? refusal(failure, stale)}
          </p>
        )}
      </div>
      <div className="flex gap-2 *:flex-1 max-sm:w-full">
        <Button disabled={saving} onClick={undo}>
          {m.grd_undo()}
        </Button>
        <Button variant="primary" loading={saving} disabled={!!invalid} onClick={save}>
          {action}
        </Button>
      </div>
    </div>
  );
}

function refusal(failure: Error | null, stale: boolean) {
  if (stale) return m.grd_conflict();
  return isClientError(failure) ? errorMessage(failure) : m.fee_unconfirmed();
}
