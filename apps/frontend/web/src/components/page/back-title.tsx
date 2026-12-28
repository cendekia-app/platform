import { Button } from "@cendekia/ui/components/button";
import { ArrowLeftIcon } from "@phosphor-icons/react";

/** A page title with the way back to its list. */
export function BackTitle({
  back,
  onBack,
  children,
}: {
  back: string;
  onBack: () => void;
  children: string;
}) {
  return (
    <span className="flex items-center gap-2">
      <Button variant="ghost" size="icon" aria-label={back} onClick={onBack}>
        <ArrowLeftIcon aria-hidden />
      </Button>
      <span className="min-w-0">{children}</span>
    </span>
  );
}
