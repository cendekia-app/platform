import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import {
  CheckCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  XCircleIcon,
} from "@heroicons/react/20/solid";
import { useMemo, type ReactNode } from "react";

const TONE = {
  info: { icon: InformationCircleIcon, cls: "bg-subtle", ink: "text-faint-foreground" },
  success: { icon: CheckCircleIcon, cls: "bg-success-soft", ink: "text-success" },
  warning: { icon: ExclamationTriangleIcon, cls: "bg-warning-soft", ink: "text-warning" },
  danger: { icon: XCircleIcon, cls: "bg-destructive-soft", ink: "text-destructive" },
} as const;

/**
 * One-line banner, at most one per page. States that ask for action (`warning`, `danger`) and
 * results (`success`) show their sentence inline; an `info` notice keeps its explanation in a
 * tooltip so a page never opens with a block of blue text.
 */
export function Notice({
  tone = "info",
  title,
  children,
  action,
  className,
}: {
  tone?: keyof typeof TONE;
  title: ReactNode;
  children?: ReactNode;
  action?: ReactNode;
  className?: string;
}) {
  const t = TONE[tone];
  const quiet = tone === "info";
  const Icon = t.icon;
  const tipContent = useMemo(
    () => (quiet && children ? <span className="block max-w-xs">{children}</span> : null),
    [quiet, children],
  );
  return (
    <div
      data-slot="notice"
      role={tone === "danger" || tone === "warning" ? "alert" : "status"}
      className={cn(
        "flex flex-col gap-3 rounded-lg sm:flex-row sm:items-center",
        quiet ? "px-3 py-2" : "px-4 py-3",
        t.cls,
        className,
      )}
    >
      {tipContent ? (
        <Tooltip content={tipContent}>
          <button
            type="button"
            aria-label="Penjelasan"
            className="shrink-0 rounded-sm outline-none focus-visible:shadow-focus"
          >
            <Icon className={cn("size-4", t.ink)} aria-hidden />
          </button>
        </Tooltip>
      ) : (
        <Icon className={cn("shrink-0", quiet ? "size-4" : "size-5", t.ink)} aria-hidden />
      )}
      <div className="min-w-0 flex-1 text-sm">
        <span className={quiet ? "text-muted-foreground" : "font-medium text-foreground"}>
          {title}
        </span>
        {children && !quiet && <span className="text-muted-foreground"> {children}</span>}
      </div>
      {action}
    </div>
  );
}
