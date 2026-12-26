import { formatRupiah } from "@cendekia/i18n";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  BuildingLibraryIcon,
  ShoppingBagIcon,
  UserGroupIcon,
} from "@heroicons/react/20/solid";
import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";

import { TxBadge, type TxKind } from "./status";

export type TxItem = {
  id: string;
  at: string;
  day: string;
  title: string;
  detail: string;
  kind: TxKind;
  amount: number;
  by: string;
};

const ICON: Record<TxKind, { icon: typeof UserGroupIcon; tone: string }> = {
  handover: { icon: UserGroupIcon, tone: "bg-muted text-muted-foreground" },
  deposit: { icon: ArrowDownLeftIcon, tone: "bg-muted text-muted-foreground" },
  spend: { icon: ShoppingBagIcon, tone: "bg-muted text-muted-foreground" },
  withdrawal: { icon: ArrowUpRightIcon, tone: "bg-muted text-muted-foreground" },
  bank: { icon: BuildingLibraryIcon, tone: "bg-muted text-muted-foreground" },
};

/** Financial ledger table: inset rounded header bar, hairline rows, amount right-aligned and signed. */
export function TxTable({
  rows,
  showDay,
  caption = "Mutasi transaksi",
}: {
  rows: TxItem[];
  showDay?: boolean;
  caption?: string;
}) {
  const reduced = useReducedMotion() ?? false;
  return (
    <div className="overflow-x-auto p-2">
      <table className="w-full min-w-2xl border-separate border-spacing-0 text-sm">
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr className="text-left text-xs text-muted-foreground [&>th]:bg-subtle [&>th]:px-3 [&>th]:py-2 [&>th]:font-medium [&>th:first-child]:rounded-l-md [&>th:last-child]:rounded-r-md">
            <th scope="col" className="w-20">
              Waktu
            </th>
            <th scope="col">Keterangan</th>
            <th scope="col">Jenis</th>
            <th scope="col">Dicatat oleh</th>
            <th scope="col" className="text-right">
              Nominal
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((t, i) => {
            const k = ICON[t.kind];
            const KindIcon = k.icon;
            return (
              <motion.tr
                key={t.id}
                initial={reduced ? false : { opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={reduced ? { duration: 0 } : { delay: 0.05 + Math.min(i, 10) * 0.025 }}
                className="group [&>td]:border-b [&>td]:px-3 [&>td]:py-3 last:[&>td]:border-0 hover:[&>td]:bg-subtle"
              >
                <td className="text-xs text-muted-foreground tabular">
                  {showDay && (
                    <div className="text-2xs font-sans text-faint-foreground">{t.day}</div>
                  )}
                  {t.at}
                </td>
                <td>
                  <TxDescriptionCell item={t} icon={KindIcon} tone={k.tone} />
                </td>
                <td>
                  <TxBadge kind={t.kind} />
                </td>
                <td>
                  <span className="flex items-center gap-2 text-muted-foreground">
                    <Avatar name={t.by} size="sm" />
                    <span className="truncate">{t.by}</span>
                  </span>
                </td>
                <td
                  className={cn(
                    "text-right font-medium tabular",
                    t.amount > 0 ? "text-foreground" : "text-muted-foreground",
                  )}
                >
                  {t.amount > 0 ? `+${formatRupiah(t.amount)}` : formatRupiah(t.amount)}
                </td>
              </motion.tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function TxDescriptionCell({
  item,
  icon: KindIcon,
  tone,
}: {
  item: TxItem;
  icon: typeof UserGroupIcon;
  tone: string;
}) {
  return (
    <div className="flex items-center gap-3">
      <span
        aria-hidden
        className={cn("grid size-8 shrink-0 place-items-center rounded-full [&_svg]:size-4", tone)}
      >
        <KindIcon />
      </span>
      <div className="min-w-0">
        <div className="truncate font-medium">{item.title}</div>
        <div className="truncate text-xs text-muted-foreground">
          <Facts>{item.detail}</Facts>
        </div>
      </div>
    </div>
  );
}
