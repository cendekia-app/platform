import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { ClockIcon } from "@heroicons/react/16/solid";

import type { Handover } from "../model/handover-repository";

export const columns = {
  "with-teacher": [m.handover_teacher, m.handover_held, "bg-faint-foreground"],
  "to-count": [m.handover_pending, m.handover_received, "bg-primary"],
  mismatch: [m.handover_difference, m.handover_review, "bg-warning"],
  posted: [m.handover_posted, m.handover_credited, "bg-success"],
} as const;

export function HandoverCard({
  row,
  onOpen,
  list = false,
}: {
  row: Handover;
  onOpen: () => void;
  list?: boolean;
}) {
  const amount = row.result ? formatRupiah(row.result.amount) : m.handover_hidden();
  const savers = m.handover_savers({ count: row.savers, total: row.students });
  const title = m.handover_class({ code: row.code });
  const badge = row.late ? (
    <Badge tone="danger">{m.handover_late()}</Badge>
  ) : row.status === "mismatch" ? (
    <Badge tone="warning">{m.handover_difference()}</Badge>
  ) : row.status === "matched" ? (
    <Badge className="h-auto max-w-full py-1 whitespace-normal" tone="success">
      {m.handover_match()}
    </Badge>
  ) : list ? (
    <Badge>{columns[row.status][0]()}</Badge>
  ) : (
    <Badge>{Math.round((row.savers * 100) / row.students)}%</Badge>
  );
  return (
    <button
      type="button"
      data-focus-key={"ho-" + row.id}
      onClick={onOpen}
      className={
        "flex w-full flex-wrap gap-3 p-3 text-start text-sm hover:bg-subtle focus-visible:shadow-focus " +
        (list ? "items-center" : "flex-col rounded-lg bg-card shadow-card hover:shadow-raised")
      }
    >
      <span className="flex flex-1 flex-wrap items-start gap-2">
        <span className="flex min-w-20 flex-1 flex-col">
          <strong className="font-semibold">{title}</strong>
          <span className="text-xs text-muted-foreground">{list ? row.teacher : savers}</span>
        </span>
        {list && <span className="text-muted-foreground">{savers}</span>}
        {badge}
      </span>
      <span className="flex flex-wrap items-center gap-2">
        <span className="font-semibold tabular">{amount}</span>
        {!list && (
          <span className="ms-auto flex items-center gap-1 text-xs text-muted-foreground">
            <ClockIcon className="size-3" aria-hidden />
            {row.at}
          </span>
        )}
        <Avatar name={row.teacher} size="sm" />
      </span>
    </button>
  );
}
