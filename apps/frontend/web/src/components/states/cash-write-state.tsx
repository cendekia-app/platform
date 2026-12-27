import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";

export function CashWriteState({
  write,
}: {
  write: {
    cancel?: (() => Promise<void>) | undefined;
    error: Error | null;
    retry: (() => void) | undefined;
  };
}) {
  if (!write.error) return null;
  return (
    <div
      role="alert"
      className={cn(
        "flex flex-col gap-3 rounded-lg p-4 text-sm",
        write.retry ? "bg-warning-soft" : "bg-destructive-soft text-destructive-ink",
      )}
    >
      {write.retry ? (
        <>
          <p>{m.cash_unsent()}</p>
          <div className="flex flex-wrap gap-2">
            <Button type="button" size="sm" onClick={write.retry}>
              {m.cash_retry()}
            </Button>
            {write.cancel && (
              <Button type="button" size="sm" variant="ghost" onClick={() => void write.cancel?.()}>
                {m.cash_cancel_retry()}
              </Button>
            )}
          </div>
        </>
      ) : write.error instanceof ApiError ? (
        write.error.title
      ) : (
        m.error_title()
      )}
    </div>
  );
}
