import { Avatar } from "@cendekia/ui/components/avatar";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

type PersonProps = {
  name: string;
  /** One line under the name; "a · b" reads as separate facts. */
  sub?: ReactNode;
  size?: "sm" | "md" | "lg";
  trailing?: ReactNode;
  className?: string;
};

/** Initials, a name and one line under it: the way a person appears in every list. */
export function Person({ name, sub, size = "md", trailing, className }: PersonProps) {
  return (
    <span className={cn("flex min-w-0 items-center gap-3", className)}>
      <Avatar name={name} size={size} aria-hidden />
      <span className="min-w-0 flex-1">
        <span className="block truncate font-medium text-foreground">{name}</span>
        {sub && (
          <span className="block truncate text-xs text-muted-foreground">
            <Facts className="mt-0.5">{sub}</Facts>
          </span>
        )}
      </span>
      {trailing}
    </span>
  );
}
