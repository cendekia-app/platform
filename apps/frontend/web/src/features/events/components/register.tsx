import type { ProgrammeDesk, ProgrammeHead, ProgrammeSaved } from "@cendekia/api-client/events";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CalendarDotsIcon, PrinterIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { printTable } from "~/components/data-transfer/export-menu";
import { Pager } from "~/components/directory/directory-card";
import { useCommand } from "~/components/forms/use-command";
import { shortPlainDay } from "~/lib/day-text";

import { events } from "../api/plans";
import { type Action, type available, checklist } from "../model/actions";
import { participant, type Change } from "./changes";

const calendarIcon = <CalendarDotsIcon />;
export type RegisterProps = {
  unit: string;
  desk: ProgrammeDesk;
  allow: ReturnType<typeof available>;
  edit: (change: Change) => void;
  save: (msg: string) => void;
};
export const dates = ({ startsOn, endsOn }: ProgrammeHead) =>
  shortPlainDay(startsOn) + (endsOn !== startsOn ? " – " + shortPlainDay(endsOn) : "");
export const count = ({ seats, capacity }: ProgrammeHead) =>
  formatNumber(seats) + " / " + formatNumber(capacity);
export const stage = {
  draft: m.evs_draft,
  open: m.evs_open,
  cancelled: m.evs_cancelled,
  reported: m.evs_reported,
};
export function CalendarLink({ unit, day }: { unit: string; day: string }) {
  return (
    <Link
      className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-primary-ink underline"
      to="/calendar"
      search={{ unit, day }}
    >
      <CalendarDotsIcon aria-hidden />
      {m.evs_calendar()}
    </Link>
  );
}

function Quick({
  unit,
  desk,
  action,
  label,
  save,
}: Pick<RegisterProps, "unit" | "desk" | "save"> & { action: Action; label: string }) {
  const command = useCommand<void, ProgrammeSaved>({
    send: (key) => events(unit).save(desk.head, key, action),
    done: () => save(action.kind === "task" ? m.evs_complete() : m.evs_marked()),
  });
  return (
    <div>
      <Button disabled={command.busy} onClick={() => command.run()}>
        {label}
      </Button>
      {command.failure && (
        <p role="alert" className="text-sm text-destructive-ink">
          {command.failure}
        </p>
      )}
    </div>
  );
}
const status = { waiting: m.evs_waiting, present: m.evs_noted, absent: m.evs_absent };
export function Roll(props: RegisterProps) {
  const { allow, desk, edit } = props;
  const [start, move] = useState(0),
    [q, search] = useState(""),
    [filter, set] = useState<"all" | "waiting">("all");
  const list = desk.seats.filter(
    (s) =>
      (filter === "all" || s.status === filter) &&
      participant(s).toLowerCase().includes(q.trim().toLowerCase()),
  );
  const offset = start >= list.length ? 0 : start;
  const filters = () => (
    <Segmented
      label={m.evs_mark()}
      options={[
        { value: "all", label: m.evs_all() },
        { value: "waiting", label: m.evs_waiting(), count: allow.remaining },
      ]}
      value={filter}
      onChange={(v) => {
        set(v);
        move(0);
      }}
    />
  );
  if (!desk.seats.length) return <EmptyState title={m.evs_no_seats()} icon={calendarIcon} />;
  return (
    <>
      <Toolbar
        inset
        search={q}
        onSearch={(v) => {
          search(v);
          move(0);
        }}
        placeholder={m.evs_look_seat()}
        actions={filters()}
      />
      {list.length ? (
        <CardBody>
          <ul className="divide-y">
            {list.slice(offset, offset + 20).map((s) => (
              <li key={s.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                <div className="min-w-0 text-sm wrap-anywhere">
                  <div className="flex flex-wrap items-center gap-2">
                    <strong>{participant(s)}</strong>
                    <Badge tone={s.status === "waiting" ? "warning" : "neutral"}>
                      {status[s.status]()}
                    </Badge>
                  </div>
                  {s.slip && (
                    <p className="mt-1 text-muted-foreground">
                      {m.evs_slip()} {s.slip}
                    </p>
                  )}
                </div>
                <div className="flex flex-wrap gap-2">
                  {allow.mark && s.status !== "present" && (
                    <Quick
                      {...props}
                      key={"in" + desk.head.version}
                      label={m.evs_noted()}
                      action={{ kind: "mark", value: { seatId: s.id, present: true } }}
                    />
                  )}
                  {allow.mark && s.status !== "absent" && (
                    <Quick
                      {...props}
                      key={"out" + desk.head.version}
                      label={m.evs_absent()}
                      action={{ kind: "mark", value: { seatId: s.id, present: false } }}
                    />
                  )}
                  {allow.withdraw && s.status !== "present" && (
                    <Button onClick={() => edit({ kind: "withdraw", seat: s })}>
                      {m.evs_withdraw()}
                    </Button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </CardBody>
      ) : (
        <EmptyState title={m.evs_no_match()} icon={calendarIcon} />
      )}
      <Pager
        previous={offset ? () => move(offset - 20) : undefined}
        next={offset + 20 < list.length ? () => move(offset + 20) : undefined}
      />
    </>
  );
}
function details({ plan, head }: ProgrammeDesk): [string, string][] {
  return [
    [m.evs_proposal(), plan.proposal],
    [m.evs_funding(), plan.funding],
    [m.evs_budget(), formatRupiah(plan.budget)],
    [m.evs_registered(), count(head)],
  ];
}
function Facts({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="grid gap-3 text-sm tabular-nums sm:grid-cols-2">
      {rows.map(([key, value]) => (
        <div key={key}>
          <dt className="text-muted-foreground">{key}</dt>
          <dd className="font-medium wrap-anywhere">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
export function Planning(props: RegisterProps) {
  const { desk, allow, unit } = props;
  const mine = allow.task && desk.plan.tasks.some((t) => t.staffId === desk.me);
  return (
    <div className="grid items-start gap-3 lg:grid-cols-2">
      <Card className={mine ? "order-last" : undefined}>
        <CardBody>
          <Facts rows={details(desk)} />
          <CalendarLink unit={unit} day={desk.head.startsOn} />
        </CardBody>
      </Card>
      <Card>
        <CardBody>
          <h2 className="font-medium">{m.evs_committee()}</h2>
          <ul className="divide-y">
            {checklist(desk.plan.tasks, desk.me).map((task) => {
              const i = task.index;
              const done = desk.done[i];
              return (
                <li
                  key={task.index}
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                >
                  <div className="min-w-0 text-sm wrap-anywhere">
                    <div className="flex flex-wrap items-center gap-2">
                      <strong>{task.work}</strong>
                      <Badge tone={done ? "success" : "neutral"}>
                        {done ? m.evs_done() : m.evs_pending()}
                      </Badge>
                    </div>
                    <p className="mt-1 text-muted-foreground">
                      {mine && task.mine
                        ? m.evs_next_task()
                        : (desk.staff.find((s) => s.id === task.staffId)?.name ??
                          m.evs_unknown())}{" "}
                      / {shortPlainDay(task.due)}
                    </p>
                  </div>
                  {allow.task && task.mine && (
                    <Quick
                      {...props}
                      key={desk.head.version}
                      label={done ? m.evs_undo() : m.evs_finish()}
                      action={{ kind: "task", value: { index: i, done: !done } }}
                    />
                  )}
                </li>
              );
            })}
          </ul>
        </CardBody>
      </Card>
    </div>
  );
}
export function Summary({ desk, allow }: RegisterProps) {
  const r = desk.report;
  const attendance: [string, string][] = [
    [m.evs_noted(), formatNumber(desk.seats.filter((s) => s.status === "present").length)],
    [m.evs_absent(), formatNumber(desk.seats.filter((s) => s.status === "absent").length)],
  ];
  const budget: [string, string] = [m.evs_budget(), formatRupiah(desk.plan.budget)];
  if (!r) {
    const finished = desk.done.filter(Boolean).length;
    return (
      <Card>
        <CardBody>
          <h2 className="mb-4 font-medium">{m.evs_printed()}</h2>
          <Facts
            rows={[
              [
                m.evs_committee(),
                formatNumber(finished) +
                  " / " +
                  formatNumber(desk.done.length) +
                  " " +
                  m.evs_done().toLowerCase(),
              ],
              [m.evs_waiting(), formatNumber(allow.remaining)],
              ...attendance,
              budget,
            ]}
          />
          <p className="mt-4 text-sm text-muted-foreground">
            {desk.head.stage !== "open"
              ? m.evs_hold()
              : allow.complete && desk.today >= desk.head.endsOn
                ? m.evs_ready()
                : m.evs_report_wait()}
          </p>
        </CardBody>
      </Card>
    );
  }
  const rows: [string, string][] = [
    budget,
    [m.evs_spent(), formatRupiah(r.spent)],
    ...attendance,
    [m.evs_proposal(), desk.plan.proposal],
    [m.evs_evidence(), r.evidence],
    [m.evs_funding(), desk.plan.funding],
    [m.evs_registered(), count(desk.head)],
    [m.evs_results(), r.results],
    [m.evs_obstacles(), r.obstacles],
    [m.evs_next(), r.next],
  ];
  return (
    <Card>
      <CardBody>
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <h2 className="font-medium">{m.evs_printed()}</h2>
          <Button
            onClick={() =>
              printTable(m.evs_report() + " " + desk.head.title, {
                header: [m.evs_item(), m.evs_detail()],
                rows: [
                  [m.evs_schedule(), dates(desk.head)],
                  [m.evs_venue(), desk.plan.venue],
                  ...rows,
                ],
              })
            }
          >
            <PrinterIcon />
            {m.evs_print()}
          </Button>
        </div>
        <Facts rows={rows} />
      </CardBody>
    </Card>
  );
}
