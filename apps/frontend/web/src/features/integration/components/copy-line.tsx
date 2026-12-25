import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { CopyIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

/** A text for another program: shown whole, selected with one press, copied with one button. */
export function CopyLine({ text, label }: { text: string; label: string }) {
  const [refused, setRefused] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(text);
      setRefused(false);
      toast.success(m.api_copied());
    } catch {
      setRefused(true);
    }
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-start gap-3 rounded-lg bg-subtle p-3">
        <output
          aria-label={label}
          className="min-w-0 flex-1 self-center font-mono text-sm wrap-anywhere select-all"
        >
          {text}
        </output>
        <Button aria-label={m.api_copy_of({ what: label })} onClick={() => void copy()}>
          <CopyIcon aria-hidden />
          {m.api_copy()}
        </Button>
      </div>
      {refused && (
        <p role="alert" className="text-sm text-destructive-ink">
          {m.api_not_copied()}
        </p>
      )}
    </div>
  );
}
