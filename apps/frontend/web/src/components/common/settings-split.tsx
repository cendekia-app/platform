import { Select } from "@cendekia/ui/components/select";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";
import type { ReactNode } from "react";

export type SplitSection<K extends string = string> = {
  key: K;
  label: string;
  icon: ReactNode;
  /** One short reading under the label: a count or a state, never a sentence. */
  sub?: string;
  /** A badge on the right for a state that needs attention (pending, error). */
  flag?: ReactNode;
  /** Rail heading the section sits under; sections keep their order inside a group. */
  group?: string;
};

/**
 * Two-pane layout for settings-like pages: a rail of option categories on the left and the chosen category's option
 * cards on the right. The rail is sticky on wide screens; on narrow ones it becomes one select above the cards, so the
 * cards keep the full width.
 */
export function SettingsSplit<K extends string>({
  label,
  sections,
  value,
  onChange,
  children,
  id = "split",
}: {
  label: string;
  sections: SplitSection<K>[];
  value: K;
  onChange: (key: K) => void;
  children: ReactNode;
  /** Distinguishes the rail highlight when two splits share a page. */
  id?: string;
}) {
  const reduce = useReducedMotion();
  const groups = [...new Set(sections.map((s) => s.group ?? ""))];

  return (
    <div className="flex flex-col items-stretch gap-4 @4xl:flex-row @4xl:items-start">
      <Select
        className="w-full @4xl:hidden pointer-coarse:min-h-11"
        aria-label={label}
        value={value}
        onValueChange={(v) => onChange(v as K)}
        options={sections.map((s) => ({ value: s.key, label: s.label, hint: s.sub }))}
      />
      <nav
        aria-label={label}
        className="hidden flex-col gap-4 @4xl:sticky @4xl:top-4 @4xl:flex @4xl:w-72 @4xl:shrink-0"
      >
        {groups.map((g) => (
          <section key={g || "all"} className="flex flex-col gap-1">
            {g && <h2 className="px-3 pb-1 text-xs font-medium text-faint-foreground">{g}</h2>}
            <ul className="flex flex-col gap-0.5">
              {sections
                .filter((s) => (s.group ?? "") === g)
                .map((s) => {
                  const active = s.key === value;
                  return (
                    <li key={s.key}>
                      <button
                        type="button"
                        aria-current={active ? "true" : undefined}
                        onClick={() => onChange(s.key)}
                        className={cn(
                          "relative flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring",
                          !active && "hover:bg-canvas-hover",
                        )}
                      >
                        {active && (
                          <motion.span
                            layoutId={`${id}-picked`}
                            transition={
                              reduce
                                ? { duration: 0 }
                                : { type: "spring", stiffness: 520, damping: 40 }
                            }
                            className="absolute inset-0 z-0 rounded-lg bg-card shadow-raised"
                            aria-hidden="true"
                          />
                        )}
                        <span
                          aria-hidden="true"
                          className="relative z-10 grid size-8 shrink-0 place-items-center rounded-md bg-card text-muted-foreground shadow-raised [&_svg]:size-4"
                        >
                          {s.icon}
                        </span>
                        <span className="relative z-10 min-w-0 flex-1">
                          <span
                            className={cn(
                              "block truncate text-sm",
                              active ? "font-semibold" : "font-medium",
                            )}
                          >
                            {s.label}
                          </span>
                          {s.sub && (
                            <span className="block truncate text-xs text-muted-foreground tabular">
                              {s.sub.replaceAll(" · ", ", ")}
                            </span>
                          )}
                        </span>
                        {s.flag && <span className="relative z-10">{s.flag}</span>}
                      </button>
                    </li>
                  );
                })}
            </ul>
          </section>
        ))}
      </nav>
      <div className="min-w-0 flex-1" aria-live="polite">
        {children}
      </div>
    </div>
  );
}

/**
 * One option on the right pane: name on the left, its current value and control on the right, an optional quiet line
 * under the name for its state. Options stack inside one card with hairlines between them.
 */
export function OptionRow({
  label,
  sub,
  value,
  control,
  tone,
}: {
  label: ReactNode;
  sub?: ReactNode;
  value?: ReactNode;
  control?: ReactNode;
  tone?: "pending";
}) {
  return (
    <li className="flex min-h-16 flex-wrap items-center gap-x-4 gap-y-2 py-3">
      <span className="min-w-0 flex-1 basis-48">
        <span className="block text-sm font-medium">{label}</span>
        {sub && (
          <span
            className={cn(
              "mt-0.5 block text-xs",
              tone === "pending" ? "text-warning-ink" : "text-muted-foreground",
            )}
          >
            <Facts>{sub}</Facts>
          </span>
        )}
      </span>
      {value && <span className="text-sm font-semibold tabular">{value}</span>}
      {control && <span className="flex shrink-0 items-center gap-2">{control}</span>}
    </li>
  );
}
