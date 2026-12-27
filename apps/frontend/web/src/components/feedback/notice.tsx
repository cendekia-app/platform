import { m } from "@cendekia/i18n/messages";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon, InfoIcon, WarningIcon, XCircleIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

const TONE = {
  info: { icon: InfoIcon, surface: "bg-subtle", ink: "text-faint-foreground" },
  success: { icon: CheckCircleIcon, surface: "bg-success-soft", ink: "text-success" },
  warning: { icon: WarningIcon, surface: "bg-warning-soft", ink: "text-warning" },
  danger: { icon: XCircleIcon, surface: "bg-destructive-soft", ink: "text-destructive" },
} as const;

type NoticeProps = {
  tone?: keyof typeof TONE;
  title: ReactNode;
  children?: ReactNode;
  action?: ReactNode;
  className?: string;
};

/**
 * A one-line banner, at most one per page. Warnings, failures and results show their sentence; an `info` notice is a
 * quiet line whose explanation waits in a tooltip, so a page never opens with a block of blue text.
 */
export function Notice({ tone = "info", title, children, action, className }: NoticeProps) {
  const t = TONE[tone];
  const quiet = tone === "info";
  const icon = (
    <t.icon
      weight="fill"
      aria-hidden
      className={cn("shrink-0", quiet ? "size-4" : "size-5", t.ink)}
    />
  );
  return (
    <div
      data-slot="notice"
      role={tone === "danger" || tone === "warning" ? "alert" : "status"}
      className={cn(
        "flex flex-col gap-3 rounded-lg sm:flex-row sm:items-center",
        quiet ? "px-3 py-2" : "px-4 py-3",
        t.surface,
        className,
      )}
    >
      <div className="flex min-w-0 flex-1 items-center gap-3">
        {quiet && children ? (
          <Tooltip content={children}>
            <button
              type="button"
              aria-label={m.notice_explain()}
              className="shrink-0 rounded-sm outline-none focus-visible:shadow-focus"
            >
              {icon}
            </button>
          </Tooltip>
        ) : (
          icon
        )}
        <div className="min-w-0 flex-1 text-sm">
          <span className={quiet ? "text-muted-foreground" : "font-medium text-foreground"}>
            {title}
          </span>
          {children && !quiet && <span className="text-muted-foreground"> {children}</span>}
        </div>
      </div>
      {action}
    </div>
  );
}
