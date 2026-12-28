import type { FollowUpTask } from "@cendekia/api-client/search";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { ArrowsClockwiseIcon, ListChecksIcon } from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import { matchingTasks } from "../model/records";

const tasksIcon = <ListChecksIcon />;
const day = (value: string) => formatDate(new Date(value), { month: "short" });
export const since = (task: FollowUpTask) => m.search_since({ day: day(task.week) });
export const reason = ({ kind, observed, days }: FollowUpTask) =>
  (kind === "alpa" ? m.search_alpa_reason : m.search_late_reason)({ observed, days });

export function TaskList({
  rows,
  refresh,
  open,
}: {
  rows: FollowUpTask[];
  refresh: () => void;
  open?: (row: FollowUpTask) => void;
}) {
  const [name, setName] = useState("");
  const [kind, setKind] = useState("all");
  const [status, setStatus] = useState("all");
  const [limit, show] = useState(15);
  const filters = rows.length > 1 || name !== "" || kind !== "all" || status !== "all";
  const matches = matchingTasks(rows, name, kind, status);
  const reload = useMemo(
    () => (
      <Button variant="ghost" aria-label={m.error_retry()} onClick={refresh}>
        <ArrowsClockwiseIcon aria-hidden />
      </Button>
    ),
    [refresh],
  );
  const reset = () => {
    setName("");
    setKind("all");
    setStatus("all");
    show(15);
  };
  return (
    <Card>
      <CardHeader
        icon={tasksIcon}
        title={open ? m.search_open_tasks() : m.search_log()}
        actions={reload}
      />
      {rows.length === 0 ? (
        <EmptyState title={open ? m.search_no_tasks() : m.search_no_log()} />
      ) : (
        <CardBody>
          {filters && (
            <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap">
              <div className="min-w-0 sm:flex-1 sm:basis-40">
                <Input
                  type="search"
                  value={name}
                  aria-label={m.search_task_filter()}
                  placeholder={m.search_task_filter()}
                  onChange={(e) => {
                    setName(e.target.value);
                    show(15);
                  }}
                />
              </div>
              <div>
                <Select
                  aria-label={m.search_reason()}
                  value={kind}
                  options={[
                    { value: "all", label: m.search_every_kind() },
                    { value: "alpa", label: m.search_absence() },
                    { value: "late", label: m.search_late() },
                  ]}
                  onValueChange={(v) => {
                    setKind(v);
                    show(15);
                  }}
                />
              </div>
              {!open && (
                <div>
                  <Select
                    aria-label={m.search_show()}
                    value={status}
                    options={[
                      { value: "all", label: m.search_every_status() },
                      { value: "open", label: m.search_open() },
                      { value: "done", label: m.search_done() },
                    ]}
                    onValueChange={(v) => {
                      setStatus(v);
                      show(15);
                    }}
                  />
                </div>
              )}
            </div>
          )}
          {matches.length === 0 ? (
            <NoMatches reset={reset} />
          ) : (
            <ul className="divide-y">
              {matches.slice(0, limit).map((task) => (
                <TaskRow key={task.id} task={task} open={open} />
              ))}
            </ul>
          )}
          {matches.length > limit && (
            <Button onClick={() => show(limit + 15)}>{m.search_more()}</Button>
          )}
        </CardBody>
      )}
    </Card>
  );
}

function NoMatches({ reset }: { reset: () => void }) {
  const action = useMemo(() => <Button onClick={reset}>{m.search_reset()}</Button>, [reset]);
  return <EmptyState title={m.search_no_results()} action={action} />;
}

function TaskRow({
  task,
  open,
}: {
  task: FollowUpTask;
  open: ((row: FollowUpTask) => void) | undefined;
}) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 py-4 text-sm last:pb-0">
      <div className="grid min-w-0 gap-1">
        <div className="flex flex-wrap items-baseline gap-x-2">
          <p className="font-semibold">{task.name}</p>
          {task.className && <span className="text-muted-foreground">{task.className}</span>}
        </div>
        <p className="tabular-nums">{reason(task)}</p>
        <p className="text-muted-foreground tabular-nums">{since(task)}</p>
        {!open && (
          <p className="text-xs text-muted-foreground tabular-nums">
            {m.search_assigned({ day: day(task.day) })}
          </p>
        )}
      </div>
      {open ? (
        <Button onClick={() => open(task)}>
          {m.search_check()}
          <span className="sr-only">{task.name}</span>
        </Button>
      ) : (
        <Badge tone={task.done ? "success" : "warning"}>
          {task.done ? m.search_done() : m.search_open()}
        </Badge>
      )}
    </li>
  );
}
