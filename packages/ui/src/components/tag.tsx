import type { ReactNode } from "react";

import { cn } from "../lib/utils";

/**
 * Tag: a quiet label for a fact about a row (class, room, channel, time). Several facts become several tags, never one
 * "a · b · c" sentence. Neutral only: colour belongs to Badge, which carries status.
 */
export function Tag({
  children,
  icon,
  wrap,
  className,
}: {
  children: ReactNode;
  icon?: ReactNode;
  /** A long fact that may break over lines. */
  wrap?: boolean;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex h-5 shrink-0 items-center gap-1 rounded-chip bg-muted px-1.5 text-xs leading-none whitespace-nowrap text-muted-foreground tabular [&_svg]:size-3 [&_svg]:text-faint-foreground",
        wrap && "h-auto max-w-full py-0.5 whitespace-normal",
        className,
      )}
    >
      {icon}
      {children}
    </span>
  );
}

/** A row of tags; empty values are skipped so callers can pass optional facts inline. */
export function Tags({
  items,
  className,
}: {
  items: (ReactNode | false | null | undefined)[];
  className?: string;
}) {
  const shown = items.filter(
    (item): item is ReactNode =>
      item !== false && item !== null && item !== undefined && item !== "",
  );
  if (!shown.length) return null;
  return (
    <span className={cn("mt-1 flex min-w-0 flex-wrap items-center gap-1", className)}>
      {shown.map((item, index) => (
        <Tag key={typeof item === "string" || typeof item === "number" ? String(item) : index}>
          {item}
        </Tag>
      ))}
    </span>
  );
}

/**
 * Renders a list of facts, or a "a · b" string, as tags and leaves any other node as it is, for components that take a
 * `sub`, `meta` or `description`. A list never runs together as one string.
 */
export function Facts({ children, className }: { children: ReactNode; className?: string }) {
  if (Array.isArray(children))
    return <Tags items={children as ReactNode[]} className={className} />;
  if (typeof children === "string" && children.includes(" · ")) {
    return <Tags items={children.split(" · ")} className={className} />;
  }
  return <>{children}</>;
}
