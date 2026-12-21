import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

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
    <div role="alert" className="grid gap-2">
      {write.retry ? (
        <>
          {m.cash_unsent()}
          <Button type="button" onClick={write.retry}>
            {m.cash_retry()}
          </Button>
          {write.cancel && (
            <Button type="button" onClick={() => void write.cancel?.()}>
              {m.cash_cancel_retry()}
            </Button>
          )}
        </>
      ) : write.error instanceof ApiError ? (
        write.error.title
      ) : (
        m.error_title()
      )}
    </div>
  );
}
