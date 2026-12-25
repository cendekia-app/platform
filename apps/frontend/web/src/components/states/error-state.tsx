import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";

/** What a person sees when a screen fails: a plain message and a way to try again. */
export function ErrorState({
  onRetry,
  title = m.error_title(),
}: {
  onRetry: () => void;
  title?: string | undefined;
}) {
  return (
    <div
      role="alert"
      data-fill
      className="flex flex-col items-center justify-center gap-3 rounded-xl bg-card p-6 text-center shadow-card"
    >
      <p className="font-medium">{title}</p>
      <Button onClick={onRetry}>{m.error_retry()}</Button>
    </div>
  );
}
