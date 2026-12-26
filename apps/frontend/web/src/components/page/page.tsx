import { m } from "@cendekia/i18n/messages";
import { Facts } from "@cendekia/ui/components/tag";
import { rise, stagger } from "@cendekia/ui/lib/motion";
import { cn } from "@cendekia/ui/lib/utils";
import { ArrowPathIcon, CalendarDaysIcon, ClockIcon } from "@heroicons/react/24/outline";
import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";
import { Children, useEffect, type ComponentProps, type ReactNode } from "react";

import { motionReady } from "~/lib/motion-features";

/**
 * The app's first page paints without its entrance, so the largest text is visible in the first frame (LCP);
 * every later page keeps the staggered rise that shows the content arriving.
 */
let firstPage = true;

/**
 * Page frame: the page spans the surface edge to edge (no max width, no inset card); the shell pads it. Blocks keep their natural height;
 * a `fill` block (a board, a calendar) takes the rest. Tips, help and offers sit in the gaps beside the feature they
 * speak about, never as a closing full-width row (Fariz, 10 Dec 2026).
 */
export function Page({ children, className }: { children: ReactNode; className?: string }) {
  // Pages start hidden only when the engine can reveal them, and never for people who ask for reduced motion.
  const reduced = useReducedMotion();
  const enter = !firstPage && motionReady() && !reduced;
  useEffect(() => {
    firstPage = false;
  }, []);
  return (
    <div className="@container flex flex-1 flex-col">
      <motion.div
        initial={enter ? "hidden" : false}
        animate="show"
        variants={stagger}
        className={cn("flex w-full flex-1 flex-col gap-3", className)}
      >
        {children}
      </motion.div>
    </div>
  );
}

/** Reveal wrapper for a page block. */
export function Block({
  className,
  children,
  fill,
  ...props
}: ComponentProps<typeof motion.div> & { fill?: boolean }) {
  return (
    <motion.div
      variants={rise}
      className={cn(fill && "flex min-h-80 flex-1 flex-col *:flex-1", className)}
      {...props}
    >
      {children}
    </motion.div>
  );
}

/**
 * Page bar: a slim full-bleed row under the site header, never a hero title. The title is 20 to 24px so it holds its own
 * against the 36px controls beside it (Fariz, 10 Dec 2026), its facts sit beside
 * it as chips, and the page's own actions sit on the right. `children` (tabs, a switch) get a second row. There is no
 * lead sentence: a page explains itself through its components. A role that only reads gets the same page without
 * write actions and no label (Fariz, 9 Dec 2026), so the page passes only the actions the role may take.
 */
export function PageHeader({
  title,
  meta,
  actions,
  children,
}: {
  title: ReactNode;
  /** Facts beside the title, each its own chip (see `Meta`). */
  meta?: ReactNode[];
  actions?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <Block className="flex flex-col">
      <div className="flex min-h-10 flex-wrap items-center gap-x-3 gap-y-2">
        <h1 className="text-xl font-semibold tracking-tight @3xl:text-2xl">{title}</h1>
        {meta?.length ? (
          <div className="flex min-w-0 flex-wrap items-center gap-1.5 text-sm text-muted-foreground">
            <Meta items={meta} />
          </div>
        ) : null}
        {actions && (
          <div className="flex w-full min-w-0 flex-wrap items-center gap-2 *:flex-1 @3xl:ml-auto @3xl:w-auto @3xl:*:flex-none">
            {actions}
          </div>
        )}
      </div>
      {children && <div className="pt-2.5">{children}</div>}
    </Block>
  );
}

/** Meta line: each fact its own quiet chip, never "a · b · c" (Fariz, 9 Dec 2026). Strings with " · " split into chips. */
export function Meta({ items }: { items: ReactNode[] }) {
  const flat = items.flatMap((item) =>
    typeof item === "string" ? item.split(" · ").filter(Boolean) : [item],
  );
  return (
    <>
      {Children.map(flat, (item) =>
        typeof item === "string" ? (
          <MetaChip icon={metaIcon(item)} label={item} />
        ) : (
          <span className="flex items-center">{item}</span>
        ),
      )}
    </>
  );
}

/**
 * What a chip beside the title may say (Fariz, 10 Dec 2026): when the data was last refreshed, the period it covers,
 * a deadline, or a rule the page does not show elsewhere. Counts and names the page already shows never go here.
 */
export const updatedAt = (time: string) => m.page_updated_at({ time });

function metaIcon(label: string) {
  if (/^(Diperbarui|Sinkron)/.test(label)) return <ArrowPathIcon />;
  if (/^(Batas|Serahkan|Tenggat|Sisa)/.test(label)) return <ClockIcon />;
  if (
    /\b(19|20)\d\d\b|semester|Semester|Hari ini|Pekan ini|^(Senin|Selasa|Rabu|Kamis|Jumat|Sabtu|Minggu)|^Per |\d+[–-]\d+ |Jan|Feb|Mar|Apr|Mei|Jun|Jul|Agu|Sep|Okt|Nov|Des/.test(
      label,
    )
  )
    return <CalendarDaysIcon />;
  return undefined;
}

/**
 * A labelled count or state beside the page title: an icon, a figure and its word, on a small pill. Settled facts
 * are a white pill with a hairline; `warn` is the soft amber fill used for anything that needs a person.
 */
export function MetaChip({
  icon,
  value,
  label,
  warn,
  onClick,
}: {
  icon?: ReactNode;
  value?: ReactNode;
  label: ReactNode;
  warn?: boolean;
  onClick?: () => void;
}) {
  const cls = cn(
    "inline-flex h-6 items-center gap-1.5 rounded-full px-2 text-xs [&_svg]:size-3.5 [&_svg]:shrink-0",
    warn ? "bg-warning-soft text-warning-ink" : "bg-card text-muted-foreground ring-hairline",
    onClick && "transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring",
    onClick && !warn && "hover:text-foreground",
  );
  const body = (
    <>
      {icon && (
        <span aria-hidden className={warn ? "text-warning" : "text-faint-foreground"}>
          {icon}
        </span>
      )}
      {value !== undefined && (
        <span
          className={cn("font-semibold tabular", warn ? "text-warning-ink" : "text-foreground")}
        >
          {value}
        </span>
      )}
      <span>{label}</span>
    </>
  );
  return onClick ? (
    <button type="button" onClick={onClick} className={cls}>
      {body}
    </button>
  ) : (
    <span className={cls}>{body}</span>
  );
}

/** Section title row: title and optional count on the left, actions on the right. */
export function SectionTitle({
  title,
  count,
  description,
  actions,
}: {
  title: ReactNode;
  count?: number;
  description?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <h2 className="flex items-center gap-2 text-sm font-semibold">
          {title}
          {count !== undefined && (
            <span className="text-sm font-normal text-faint-foreground tabular">{count}</span>
          )}
        </h2>
        {description && (
          <div className="text-sm text-muted-foreground">
            <Facts>{description}</Facts>
          </div>
        )}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </div>
  );
}
