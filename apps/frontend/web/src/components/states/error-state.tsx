import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

/** What a person sees when a screen fails: a plain message and a way to try again. */
export function ErrorState({ onRetry }: { onRetry: () => void }) {
  return (
    <div
      role="alert"
      className="flex flex-col items-start gap-3 rounded-xl bg-card p-6 shadow-card"
    >
      <p className="font-medium">{m.error_title()}</p>
      <Button variant="outline" onClick={onRetry}>
        {m.error_retry()}
      </Button>
    </div>
  );
}
