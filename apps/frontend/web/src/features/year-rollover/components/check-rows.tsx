import type { RolloverCheck } from "@cendekia/api-client/roster";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import {
  CaretRightIcon,
  CheckCircleIcon,
  WarningCircleIcon,
  XCircleIcon,
} from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";

import { checkText } from "../model/checks";

const inClasses: RolloverCheck["code"][] = new Set([
  "teacher_invalid",
  "over_capacity",
  "class_invalid",
]);

/** What must be finished before the year opens, then what the principal should know. */
export function CheckRows({
  checks,
  done,
  classes,
}: {
  checks: RolloverCheck[];
  done: boolean;
  /** The year whose classes this person may open. */
  classes?: string;
}) {
  if (done) return null;
  if (!checks.length)
    return (
      <p className="flex gap-2.5 px-5 py-4 text-sm">
        <CheckCircleIcon weight="fill" aria-hidden className="size-5 shrink-0 text-success" />
        {m.roll_checks_clear()}
      </p>
    );
  return (
    <div className="flex flex-col gap-4 px-5 py-4">
      {(["blocker", "warning"] as const).map((severity) => {
        const rows = checks.filter((check) => check.severity === severity);
        return (
          rows.length > 0 && (
            <section key={severity} className="flex flex-col gap-1">
              <h2 className="text-xs font-medium text-muted-foreground">
                {severity === "blocker" ? m.roll_check_blocker() : m.roll_check_warning()}
              </h2>
              <ul>
                {rows.map((check) => (
                  <li key={check.code}>
                    <CheckRow check={check} classes={classes} />
                  </li>
                ))}
              </ul>
            </section>
          )
        );
      })}
    </div>
  );
}

function CheckRow({ check, classes }: { check: RolloverCheck; classes?: string }) {
  const Icon = check.severity === "blocker" ? XCircleIcon : WarningCircleIcon;
  const text = (
    <>
      <Icon
        weight="fill"
        aria-hidden
        className={cn(
          "mt-0.5 size-5 shrink-0",
          check.severity === "blocker" ? "text-destructive" : "text-warning",
        )}
      />
      <span className="min-w-0 flex-1 wrap-anywhere">
        {checkText(check)}
        {check.totalAmount !== undefined && (
          <span className="block font-semibold tabular">{formatRupiah(check.totalAmount)}</span>
        )}
      </span>
    </>
  );
  if (!classes || !inClasses.has(check.code))
    return <div className="flex gap-2.5 py-2 text-sm">{text}</div>;
  return (
    <Link
      to="/institution/structure"
      search={(previous) => ({ ...previous, tahun: classes })}
      className="-mx-2 flex min-h-11 gap-2.5 rounded-md px-2 py-2 text-sm outline-none hover:bg-subtle focus-visible:shadow-focus"
    >
      {text}
      <CaretRightIcon aria-hidden className="mt-1 size-4 shrink-0 text-faint-foreground" />
    </Link>
  );
}
