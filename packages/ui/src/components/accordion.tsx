import { ChevronDownIcon } from "@heroicons/react/20/solid";
import { Accordion as AccordionPrimitive } from "radix-ui";
import type { ReactNode } from "react";

import { cn } from "../lib/utils";
import { Facts } from "./tag";

export type AccordionItem = {
  value: string;
  title: ReactNode;
  /** One short line under the title: a count, a date, a status. */
  meta?: ReactNode;
  /** Leading glyph, usually a GlyphTile or an icon. */
  lead?: ReactNode;
  /** Right-aligned figure or tag before the chevron. */
  aside?: ReactNode;
  content: ReactNode;
  disabled?: boolean;
};

/**
 * Disclosure list for content read one section at a time (FAQ, rule groups, report card subjects).
 * `inset` sits inside a Card with hairline dividers; `separate` gives each item its own surface.
 */
export function Accordion({
  items,
  type = "single",
  defaultValue,
  variant = "inset",
  className,
}: {
  items: AccordionItem[];
  type?: "single" | "multiple";
  defaultValue?: string | string[];
  variant?: "inset" | "separate";
  className?: string;
}) {
  const body = items.map((it) => (
    <AccordionPrimitive.Item
      key={it.value}
      value={it.value}
      disabled={it.disabled}
      className={cn(
        "group/acc",
        variant === "separate"
          ? "rounded-xl bg-card shadow-card data-[state=open]:shadow-raised"
          : "border-b last:border-b-0",
      )}
    >
      <AccordionPrimitive.Header asChild>
        <h3>
          <AccordionPrimitive.Trigger
            className={cn(
              "flex min-h-14 w-full items-center gap-3 px-4 py-3 text-left transition-colors outline-none",
              "hover:bg-subtle/60 focus-visible:bg-subtle/60 focus-visible:shadow-focus disabled:opacity-50",
              variant === "separate"
                ? "rounded-xl"
                : "group-first/acc:rounded-t-xl group-last/acc:data-[state=closed]:rounded-b-xl",
            )}
          >
            {it.lead && <span className="shrink-0">{it.lead}</span>}
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-sm font-medium">{it.title}</span>
              {it.meta && (
                <span className="truncate text-xs text-muted-foreground">
                  <Facts className="mt-0.5">{it.meta}</Facts>
                </span>
              )}
            </span>
            {it.aside && (
              <span className="shrink-0 text-sm text-muted-foreground tabular">{it.aside}</span>
            )}
            <ChevronDownIcon
              aria-hidden
              className="size-5 shrink-0 text-faint-foreground transition-transform duration-200 ease-out group-data-[state=open]/acc:rotate-180"
            />
          </AccordionPrimitive.Trigger>
        </h3>
      </AccordionPrimitive.Header>
      <AccordionPrimitive.Content className="overflow-hidden data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down">
        <div className="px-4 pt-1 pb-4 text-sm text-muted-foreground">{it.content}</div>
      </AccordionPrimitive.Content>
    </AccordionPrimitive.Item>
  ));

  const cls = cn(variant === "separate" ? "flex flex-col gap-2" : "flex flex-col", className);
  return type === "multiple" ? (
    <AccordionPrimitive.Root
      type="multiple"
      defaultValue={Array.isArray(defaultValue) ? defaultValue : undefined}
      className={cls}
    >
      {body}
    </AccordionPrimitive.Root>
  ) : (
    <AccordionPrimitive.Root
      type="single"
      collapsible
      defaultValue={typeof defaultValue === "string" ? defaultValue : undefined}
      className={cls}
    >
      {body}
    </AccordionPrimitive.Root>
  );
}
