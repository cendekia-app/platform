import { CheckIcon } from "@heroicons/react/20/solid";
import type { ReactNode } from "react";

/** After a save: what happened, who acts next, and the way there. */
export function FlowTrail({
  done,
  next,
  action,
}: {
  done: string;
  next: string;
  action?: ReactNode;
}) {
  return (
    <output className="block rounded-lg bg-subtle p-4 text-sm">
      <p className="flex items-center gap-2 font-medium text-foreground">
        <CheckIcon className="size-4 shrink-0 text-success" aria-hidden />
        {done}
      </p>
      <p className="mt-1 text-muted-foreground">{next}</p>
      {action && <div className="mt-3">{action}</div>}
    </output>
  );
}
