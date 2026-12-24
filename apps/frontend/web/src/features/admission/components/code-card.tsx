import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { CopyIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

/** The code of an application, shown once, large enough to photograph or write down. */
export function CodeCard({ code }: { code: string }) {
  const [refused, setRefused] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(code);
      toast.success(m.apply_code_copied());
    } catch {
      setRefused(true);
    }
  };
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl bg-subtle px-4 py-6 text-center">
      <p className="text-sm text-muted-foreground">{m.apply_code()}</p>
      <output className="font-mono text-lg font-semibold tracking-wide select-all sm:text-2xl">
        {code}
      </output>
      <Button onClick={() => void copy()}>
        <CopyIcon aria-hidden />
        {m.apply_code_copy()}
      </Button>
      {refused && (
        <p role="alert" className="text-sm">
          {m.apply_code_write()}
        </p>
      )}
    </div>
  );
}
