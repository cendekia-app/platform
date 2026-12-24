import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

import { errorMessage } from "~/api/errors";

/** Loads the next page of a part, and says why when that failed. */
export function MoreButton({
  query,
  label = m.deposit_more(),
}: {
  query: {
    hasNextPage: boolean;
    isFetchingNextPage: boolean;
    isFetchNextPageError: boolean;
    error: unknown;
    fetchNextPage: () => unknown;
  };
  label?: string;
}) {
  if (!query.hasNextPage) return null;
  return (
    <div className="mt-3 flex flex-col items-start gap-2">
      {query.isFetchNextPageError && (
        <p role="alert" className="text-sm text-destructive-ink">
          {errorMessage(query.error)}
        </p>
      )}
      <Button
        className="min-h-11"
        disabled={query.isFetchingNextPage}
        onClick={() => void query.fetchNextPage()}
      >
        {label}
      </Button>
    </div>
  );
}
