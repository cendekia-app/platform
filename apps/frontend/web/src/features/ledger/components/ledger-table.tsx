import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Facts, Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  ArrowUturnLeftIcon,
  BuildingLibraryIcon,
  ShoppingBagIcon,
  UserGroupIcon,
} from "@heroicons/react/20/solid";
import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";

import { motionReady } from "~/lib/motion-features";

import { findReversalFor, type LedgerEntry, type LedgerKind } from "../model/ledger-repository";
import { formatSignedRupiah, LedgerKindBadge } from "./ledger-kind-badge";

const KIND_ICON: Record<LedgerKind, typeof UserGroupIcon> = {
  handover: UserGroupIcon,
  deposit: ArrowDownLeftIcon,
  spend: ShoppingBagIcon,
  withdrawal: ArrowUpRightIcon,
  bank: BuildingLibraryIcon,
  reversal: ArrowUturnLeftIcon,
};

export function LedgerTable({
  rows,
  allRows,
  onSelect,
}: {
  rows: readonly LedgerEntry[];
  allRows: readonly LedgerEntry[];
  onSelect: (entry: LedgerEntry) => void;
}) {
  const reduced = useReducedMotion();
  const animateRow = motionReady() && !reduced;

  if (rows.length === 0) {
    return (
      <p className="px-4 py-8 text-center text-sm text-muted-foreground">{m.ledger_empty()}</p>
    );
  }

  return (
    <div className="overflow-x-auto p-2">
      <table className="w-full min-w-2xl border-separate border-spacing-0 text-sm">
        <thead>
          <tr className="text-left text-xs text-muted-foreground [&>th]:bg-subtle [&>th]:px-3 [&>th]:py-2 [&>th]:font-medium [&>th:first-child]:rounded-l-md [&>th:last-child]:rounded-r-md">
            <th className="w-24">{m.ledger_col_time()}</th>
            <th>{m.ledger_col_description()}</th>
            <th>{m.ledger_col_kind()}</th>
            <th>{m.ledger_col_recorded_by()}</th>
            <th className="text-right">{m.ledger_col_amount()}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((entry, index) => {
            const Icon = KIND_ICON[entry.kind];
            const reversal = findReversalFor(allRows, entry.id);
            return (
              <motion.tr
                key={entry.id}
                initial={animateRow ? { opacity: 0 } : false}
                animate={{ opacity: 1 }}
                transition={animateRow ? { delay: Math.min(index * 0.03, 0.3) } : { duration: 0 }}
                className="group [&>td]:border-b [&>td]:px-3 [&>td]:py-3 last:[&>td]:border-0 hover:[&>td]:bg-subtle"
              >
                <td className="text-xs text-muted-foreground tabular">
                  <div className="font-sans text-[11px] text-faint-foreground">{entry.day}</div>
                  {entry.at}
                </td>
                <td>
                  <button
                    type="button"
                    onClick={() => onSelect(entry)}
                    aria-label={m.ledger_row_open({ title: entry.title })}
                    className="flex w-full min-w-0 items-center gap-3 rounded-md text-left focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none pointer-coarse:min-h-11"
                  >
                    <span
                      aria-hidden
                      className="grid size-8 shrink-0 place-items-center rounded-full bg-muted text-muted-foreground [&_svg]:size-4"
                    >
                      <Icon />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="flex flex-wrap items-center gap-1.5">
                        <span className="truncate font-medium text-foreground">{entry.title}</span>
                        {reversal && <Tag>{m.ledger_detail_reversed_by({ id: reversal.id })}</Tag>}
                      </span>
                      <span className="block truncate text-xs text-muted-foreground">
                        <Facts>{entry.detail}</Facts>
                      </span>
                    </span>
                  </button>
                </td>
                <td>
                  <LedgerKindBadge kind={entry.kind} />
                </td>
                <td>
                  <span className="flex items-center gap-2 text-muted-foreground">
                    <Avatar name={entry.by} size="sm" />
                    <span className="truncate">{entry.by}</span>
                  </span>
                </td>
                <td
                  className={cn(
                    "text-right font-medium whitespace-nowrap tabular",
                    entry.amount > 0 ? "text-foreground" : "text-muted-foreground",
                  )}
                >
                  {formatSignedRupiah(entry.amount)}
                </td>
              </motion.tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
