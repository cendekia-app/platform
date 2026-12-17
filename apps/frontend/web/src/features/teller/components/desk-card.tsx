import { Card } from "@cendekia/ui/components/card";
import { Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import type { Icon } from "~/components/dashboard/icon";

export function DeskCard({
  icon: Glyph,
  title,
  description,
  children,
  className,
}: {
  icon: Icon;
  title: string;
  description?: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <Card className={cn("flex min-w-0 flex-col overflow-hidden", className)}>
      <header className="flex min-h-14 flex-wrap items-center gap-3 px-5 pt-5 pb-1">
        <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-card shadow-raised">
          <Glyph className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <h2 className="text-base font-semibold tracking-tight">{title}</h2>
          {description && (
            <Tag className="h-auto max-w-full py-0.5 whitespace-normal">{description}</Tag>
          )}
        </div>
      </header>
      <div className="flex min-w-0 flex-1 flex-col gap-3 px-5 pt-3 pb-5">{children}</div>
    </Card>
  );
}
export function CardFooter({ children }: { children: ReactNode }) {
  return (
    <footer className="-mx-5 mt-auto -mb-5 flex flex-wrap items-center justify-between gap-3 border-t border-border px-5 py-3 text-sm text-muted-foreground">
      {children}
    </footer>
  );
}
