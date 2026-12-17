import {
  Children,
  createElement,
  isValidElement,
  type ComponentProps,
  type ReactElement,
  type ReactNode,
} from "react";

import { figureGlyph } from "../lib/glyph-for";
import { cn } from "../lib/utils";
import { Facts } from "./tag";

type CardProps = ComponentProps<"section"> & {
  sheetClassName?: string;
};

/**
 * The one card in Cendekia (DESIGN.md "Cards"): a white island, 16px radius, a hairline and a faint lift.
 * Children are sorted automatically: `<CardHeader>` on top, `<CardFooter>` below a hairline, everything else in
 * the body sheet.
 */
export function Card({ className, sheetClassName, children, ...props }: CardProps) {
  const header: ReactNode[] = [];
  const footer: ReactNode[] = [];
  const body: ReactNode[] = [];

  Children.forEach(children, (child) => {
    if (isValidElement(child) && (child as ReactElement).type === CardHeader) header.push(child);
    else if (isValidElement(child) && (child as ReactElement).type === CardFooter)
      footer.push(child);
    else body.push(child);
  });

  return (
    <section
      data-slot="card"
      className={cn(
        "group/card relative flex min-w-0 flex-col overflow-hidden rounded-xl bg-card text-card-foreground shadow-card",
        className,
      )}
      {...props}
    >
      {header}
      <div data-slot="card-sheet" className={cn("flex min-w-0 flex-1 flex-col", sheetClassName)}>
        {body}
      </div>
      {footer}
    </section>
  );
}

type CardHeaderProps = Omit<ComponentProps<"header">, "title"> & {
  icon?: ReactNode | false;
  title?: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
};

/**
 * Card header in the preview grammar: 40px raised icon tile (auto-resolved from `title` unless `icon={false}`),
 * 16px semibold title, `<Facts>` pill-tag metadata under it, and right-aligned actions.
 * When `title` is omitted, renders `children` directly for backwards compatibility with `CardTitle`/`CardDescription`.
 */
export function CardHeader({
  icon,
  title,
  description,
  actions,
  children,
  className,
  ...props
}: CardHeaderProps) {
  if (title === undefined) {
    return (
      <header
        data-slot="card-header"
        className={cn("flex flex-col gap-1 p-6", className)}
        {...props}
      >
        {children}
      </header>
    );
  }

  const resolvedIcon =
    icon === false
      ? null
      : (icon ?? (typeof title === "string" ? createElement(figureGlyph(title)) : null));

  return (
    <header
      data-slot="card-header"
      className={cn("flex min-h-14 flex-wrap items-center gap-3 px-5 pt-5 pb-1", className)}
      {...props}
    >
      {resolvedIcon && (
        <span
          aria-hidden="true"
          className="grid size-10 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised [&_svg]:size-5"
        >
          {resolvedIcon}
        </span>
      )}
      <div className="min-w-32 flex-1">
        <h3 className="line-clamp-2 text-md font-semibold tracking-snug text-balance text-foreground">
          {title}
        </h3>
        {description && (
          <div className="truncate text-sm text-muted-foreground">
            <Facts className="mt-0.5">{description}</Facts>
          </div>
        )}
      </div>
      {actions && (
        <div className="scrollbar-none flex max-w-full shrink-0 items-center gap-1.5 overflow-x-auto">
          {actions}
        </div>
      )}
    </header>
  );
}

/** Inset padding for content on the white sheet. */
export function CardBody({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="card-body"
      className={cn("flex flex-1 flex-col px-5 pt-3 pb-5", className)}
      {...props}
    />
  );
}

/** Card footer: a hairline, then a muted link row or an action bar with `actions`. */
export function CardFooter({
  className,
  actions,
  ...props
}: ComponentProps<"footer"> & { actions?: boolean }) {
  return (
    <footer
      data-slot="card-footer"
      className={cn(
        "flex items-center gap-2 border-t border-border px-5 py-3 text-sm text-muted-foreground",
        actions && "flex-wrap gap-3",
        className,
      )}
      {...props}
    />
  );
}

/** Alias kept for existing call sites: a tray with a plain label. */
export function Tray({
  label,
  icon,
  aside,
  className,
  innerClassName,
  children,
  ...props
}: Omit<ComponentProps<"section">, "title"> & {
  label: ReactNode;
  icon?: ReactNode | false;
  aside?: ReactNode;
  innerClassName?: string;
}) {
  return (
    <Card className={className} sheetClassName={innerClassName} {...props}>
      <CardHeader icon={icon} title={label} actions={aside} />
      {children}
    </Card>
  );
}

export function CardTitle({ className, ...props }: ComponentProps<"div">) {
  return (
    <div data-slot="card-title" className={cn("text-lg font-semibold", className)} {...props} />
  );
}

export function CardDescription({ className, ...props }: ComponentProps<"p">) {
  return (
    <p
      data-slot="card-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  );
}

export function CardContent({ className, ...props }: ComponentProps<"div">) {
  return <div data-slot="card-content" className={cn("px-6 pb-6", className)} {...props} />;
}

export function CardFooter({ className, ...props }: ComponentProps<"footer">) {
  return (
    <footer
      data-slot="card-footer"
      className={cn(
        "flex items-center gap-2 border-t border-border px-5 py-3 text-sm text-muted-foreground",
        className,
      )}
      {...props}
    />
  );
}
