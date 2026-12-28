import { formatDate, formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListLoading } from "@cendekia/ui/components/list-state";
import { CheckCircleIcon, ChevronRightIcon } from "@heroicons/react/24/outline";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import type { NavPath } from "~/app/navigation";
import { useDirectory } from "~/lib/directory";

import type { Task } from "../model/worklist";

const kinds: Record<
  Task["kind"],
  { to: NavPath; title: () => string; badge: () => string; tone: BadgeTone }
> = {
  break: {
    to: "/audit",
    title: m.console_task_break,
    badge: m.console_audit,
    tone: "danger",
  },
  notice: {
    to: "/incidents",
    title: m.console_task_notice,
    badge: m.console_incident,
    tone: "danger",
  },
  difference: {
    to: "/reconciliation-runs",
    title: m.console_task_difference,
    badge: m.console_task_money,
    tone: "danger",
  },
  "top-up": {
    to: "/credits",
    title: m.console_task_top_up,
    badge: m.console_task_payment,
    tone: "warning",
  },
  "sign-up": {
    to: "/sign-ups",
    title: m.console_task_signup,
    badge: m.console_signups,
    tone: "info",
  },
  ticket: {
    to: "/support",
    title: m.console_task_ticket,
    badge: m.console_support,
    tone: "warning",
  },
  renewal: {
    to: "/agreements",
    title: m.console_task_renewal,
    badge: m.console_agreements,
    tone: "info",
  },
};
const shownFirst = 6;

function when(task: Task) {
  if (task.kind === "renewal") return m.console_task_ends({ date: formatDate(new Date(task.at)) });
  const time = formatDateTime(new Date(task.at));
  return task.kind === "notice" ? m.console_notice_due({ time }) : time;
}

/** The team's work for today, each row leading to the page where it is done. */
export function Tasks({ tasks, loading }: { tasks: Task[]; loading: boolean }) {
  const { nameOf } = useDirectory();
  const [all, setAll] = useState(false);
  const shown = all ? tasks : tasks.slice(0, shownFirst);
  return (
    <Card className="h-full">
      <CardHeader title={m.console_tasks()} />
      {loading && !tasks.length ? (
        <ListLoading rows={4} columns={2} />
      ) : shown.length ? (
        <ul className="flex flex-col p-1.5">
          {shown.map((task) => {
            const kind = kinds[task.kind];
            return (
              <li key={`${task.kind}-${task.id}`}>
                <Link
                  to={kind.to}
                  className="flex items-center gap-3 rounded-lg px-3.5 py-2.5 text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
                >
                  <span className="grid min-w-0 flex-1 gap-0.5">
                    <span className="truncate font-medium">
                      {task.kind === "top-up"
                        ? m.console_task_top_up_amount({ amount: formatRupiah(task.amount) })
                        : kind.title()}
                    </span>
                    <span className="truncate text-xs text-muted-foreground tabular">
                      {task.kind === "sign-up" ? task.name : nameOf(task.about)}, {when(task)}
                    </span>
                  </span>
                  <Badge tone={kind.tone} className="hidden sm:inline-flex">
                    {kind.badge()}
                  </Badge>
                  <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-faint-foreground" />
                </Link>
              </li>
            );
          })}
        </ul>
      ) : (
        <EmptyState
          icon={<CheckCircleIcon />}
          title={m.console_tasks_none()}
          description={m.console_tasks_none_next()}
        />
      )}
      {!all && tasks.length > shownFirst && (
        <CardFooter className="justify-center">
          <Button variant="ghost" onClick={() => setAll(true)}>
            {m.console_tasks_all({ count: tasks.length })}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}
