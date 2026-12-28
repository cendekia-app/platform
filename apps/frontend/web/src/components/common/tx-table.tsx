import { formatRupiah } from "@cendekia/i18n";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Facts } from "@cendekia/ui/components/tag";
import { motionReady } from "@cendekia/ui/lib/motion-features";
import { scrollStop } from "@cendekia/ui/lib/scroll-stop";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowUturnLeftIcon,
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  BuildingLibraryIcon,
  ShoppingBagIcon,
  UserGroupIcon,
} from "@heroicons/react/20/solid";
import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";

export type TxKind = "handover" | "deposit" | "spend" | "withdrawal" | "bank" | "reversal";

export type TxRow = {
  id: string;
  at: string;
  day?: string;
  title: string;
  detail: string;
  kind: TxKind;
  by: string;
  /** Integer rupiah; positive for inflow, negative for outflow. */
  amount: number;
  action?: { label: string; open: () => void };
  status?: string;
  kindLabel?: string;
};

const KIND_META: Record<TxKind, { icon: typeof UserGroupIcon; label: string; tone: BadgeTone }> = {
  reversal: { icon: ArrowUturnLeftIcon, label: "Koreksi", tone: "neutral" },
  handover: { icon: UserGroupIcon, label: "Serah", tone: "info" },
  deposit: { icon: ArrowDownLeftIcon, label: "Setor", tone: "success" },
  spend: { icon: ShoppingBagIcon, label: "Belanja", tone: "warning" },
  withdrawal: { icon: ArrowUpRightIcon, label: "Tarik", tone: "danger" },
  bank: { icon: BuildingLibraryIcon, label: "Bank", tone: "neutral" },
};

function signedRupiah(amount: number): string {
  if (amount > 0) return `+${formatRupiah(amount)}`;
  return formatRupiah(amount);
}

const defaultColumns: [string, string, string, string, string] = [
  "Waktu",
  "Keterangan",
  "Jenis",
  "Dicatat oleh",
  "Nominal",
];
/** Inset rounded header bar, airy hairline rows, illustrated actor avatar, and right-aligned signed rupiah. */
export function TxTable({
  rows,
  showDay,
  columns = defaultColumns,
  formatAmount = signedRupiah,
}: {
  rows: TxRow[];
  showDay?: boolean;
  columns?: [string, string, string, string, string];
  formatAmount?: (value: number) => string;
}) {
  const reduced = useReducedMotion() || !motionReady();
  return (
    <div
      ref={scrollStop}
      className="overflow-x-auto p-2 outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
    >
      <table className="w-full min-w-2xl border-separate border-spacing-0 text-sm">
        <thead>
          <tr className="text-left text-xs text-muted-foreground [&>th]:bg-subtle [&>th]:px-3 [&>th]:py-2 [&>th]:font-medium [&>th:first-child]:rounded-l-md [&>th:last-child]:rounded-r-md">
            <th className="w-20">{columns[0]}</th>
            <th>{columns[1]}</th>
            <th>{columns[2]}</th>
            <th>{columns[3]}</th>
            <th className="text-right">{columns[4]}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((t, index) => {
            const meta = KIND_META[t.kind];
            const Icon = meta.icon;
            return (
              <motion.tr
                key={t.id}
                initial={reduced ? false : { opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={
                  reduced ? { duration: 0 } : { delay: Math.min(0.15 + index * 0.03, 0.45) }
                }
                className="group [&>td]:border-b [&>td]:px-3 [&>td]:py-3 last:[&>td]:border-0 hover:[&>td]:bg-subtle"
              >
                <td className="text-xs text-muted-foreground tabular">
                  {showDay && t.day && (
                    <div className="font-sans text-xs text-faint-foreground">{t.day}</div>
                  )}
                  {t.at}
                </td>
                <td aria-label={t.action ? undefined : t.title} className="relative">
                  <div className="flex items-center gap-3">
                    <span
                      aria-hidden="true"
                      className="grid size-8 shrink-0 place-items-center rounded-full bg-muted text-muted-foreground [&_svg]:size-4"
                    >
                      <Icon />
                    </span>
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 font-medium">
                        {t.action ? (
                          <button
                            type="button"
                            className="truncate text-start after:absolute after:inset-0 focus-visible:ring-2 focus-visible:ring-ring"
                            aria-label={t.action.label}
                            onClick={t.action.open}
                          >
                            {t.title}
                          </button>
                        ) : (
                          t.title
                        )}
                        {t.status && <Facts>{t.status}</Facts>}
                      </div>
                      <div className="truncate text-xs text-muted-foreground">
                        <Facts>{t.detail}</Facts>
                      </div>
                    </div>
                  </div>
                </td>
                <td>
                  <Badge tone={meta.tone}>{t.kindLabel ?? meta.label}</Badge>
                </td>
                <td>
                  <span className="flex items-center gap-2 text-muted-foreground">
                    <Avatar name={t.by} size="xs" aria-hidden="true" />
                    {t.by}
                  </span>
                </td>
                <td
                  className={cn(
                    "text-right font-medium tabular",
                    t.amount > 0 ? "text-foreground" : "text-muted-foreground",
                  )}
                >
                  {formatAmount(t.amount)}
                </td>
              </motion.tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
