import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { ClockIcon } from "@heroicons/react/16/solid";

import { Money } from "~/components/dashboard/money";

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
    <Badge
      tone={row.status === "posted" ? "success" : row.status === "to-count" ? "info" : "neutral"}
    >
      {columns[row.status][0]()}
    </Badge>
  ) : (
    <Badge>{Math.round((row.savers * 100) / row.students)}%</Badge>
  );

  if (list) {
    return (
      <button
        type="button"
        data-focus-key={"ho-" + row.id}
        onClick={onOpen}
        className="flex w-full items-center gap-4 px-4 py-3 text-start text-sm transition-colors outline-none hover:bg-subtle focus-visible:bg-subtle focus-visible:shadow-focus"
      >
        <span className="w-20 shrink-0 font-semibold">{title}</span>
        <span className="flex min-w-0 flex-1 items-center gap-2 text-muted-foreground">
          <Avatar name={row.teacher} size="sm" />
          <span className="truncate">{row.teacher}</span>
        </span>
        <span className="hidden w-36 text-muted-foreground sm:block">{savers}</span>
        {badge}
        <span className="w-32 text-right font-semibold tabular">
          {row.result ? <Money value={row.result.amount} /> : m.handover_hidden()}
        </span>
      </button>
    );
  }

  return (
    <button
      type="button"
      data-focus-key={"ho-" + row.id}
      onClick={onOpen}
      className="group flex w-full flex-col gap-3 rounded-lg bg-card p-3 text-start text-sm shadow-card transition-shadow outline-none hover:shadow-raised focus-visible:shadow-focus"
    >
      <span className="flex w-full items-start gap-2">
        <span className="min-w-0 flex-1">
          <strong className="block font-semibold text-foreground">{title}</strong>
          <span className="block truncate text-xs text-muted-foreground">{savers}</span>
        </span>
        {badge}
      </span>
      <span className="flex w-full items-center gap-2">
        <span className="text-sm font-semibold tabular">
          {row.result ? <Money value={row.result.amount} /> : m.handover_hidden()}
        </span>
        <span className="ms-auto flex items-center gap-1 text-xs text-faint-foreground tabular">
          <ClockIcon className="size-3" aria-hidden />
          {row.at}
        </span>
        <Avatar name={row.teacher} size="xs" />
      </span>
    </button>
  );
}
