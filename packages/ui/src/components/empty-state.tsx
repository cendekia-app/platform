import { TrayIcon } from "@phosphor-icons/react";
import type { ComponentProps, ReactNode } from "react";

import { cn } from "../lib/utils";

type EmptyStateProps = Omit<ComponentProps<"div">, "title"> & {
  /** What is missing, for example "Belum ada setoran bulan ini". */
  title: ReactNode;
  /** One sentence on the way out, when the title alone does not say it. */
  description?: ReactNode;
  /** A neutral Phosphor glyph for the tile; a tray by default. */
  icon?: ReactNode;
  /** The one way out, usually a single Button. */
  action?: ReactNode;
};

/** An empty or no-result view: says what is missing and offers one action. */
export function EmptyState({
  title,
  description,
  icon,
  action,
  className,
  ...props
}: EmptyStateProps) {
  return (
    <div
      data-slot="empty-state"
      className={cn(
        "flex flex-1 flex-col items-center justify-center gap-3 px-6 py-12 text-center",
        className,
      )}
      {...props}
    >
      <span
        aria-hidden="true"
        className="grid size-10 place-items-center rounded-md bg-card text-foreground shadow-raised [&_svg]:size-5"
      >
        {icon ?? <TrayIcon />}
      </span>
      <div className="flex flex-col gap-1">
        <p className="text-md font-semibold text-foreground">{title}</p>
        {description ? (
          <p className="max-w-xs text-sm text-muted-foreground">{description}</p>
        ) : null}
      </div>
      {action}
    </div>
  );
}
