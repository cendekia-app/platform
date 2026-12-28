import type { ProgrammeDesk, ProgrammeList } from "@cendekia/api-client/events";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ArrowClockwiseIcon,
  ArrowLeftIcon,
  CalendarDotsIcon,
  CheckIcon,
  PencilSimpleIcon,
  PlusIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { events } from "../api/plans";
import { available, type Grants } from "../model/actions";
import { Changes, type Change } from "./changes";
import { Plan } from "./plan";
import { CalendarLink, count, dates, Planning, Roll, stage, Summary } from "./register";

const calendarIcon = <CalendarDotsIcon />;
type Props = { unit: string; can: Grants; account?: string };
type Navigation = Props & { data: ProgrammeList; open: (id?: string) => void; refresh: () => void };
function Refresh({ refresh }: { refresh: () => void }) {
  return (
    <Button onClick={refresh}>
      <ArrowClockwiseIcon />
      {m.evs_refresh()}
    </Button>
  );
}
function List({ unit, data, open, refresh, can }: Navigation) {
  const [creating, show] = useState(false),
    [q, search] = useState(""),
    [start, move] = useState(0);
  const [filter, set] = useState<"all" | "active" | "draft">("all");
  const plans = data.items.filter(
    (h) =>
      (filter === "all" || (filter === "active" ? h.stage === "open" : h.stage === "draft")) &&
      h.title.toLowerCase().includes(q.trim().toLowerCase()),
  );
  const offset = start >= plans.length ? 0 : start;
  const filters = () => (
    <Segmented
      label={m.evs_title()}
      value={filter}
      onChange={(v) => {
        set(v);
        move(0);
      }}
      options={[
        { value: "all", label: m.evs_all() },
        { value: "active", label: m.evs_active() },
        { value: "draft", label: m.evs_waiting_approval() },
      ]}
    />
  );
  const calendarLink = () => can.create && <CalendarLink unit={unit} day={data.today} />;
  const add = can.create && (
    <Button variant="primary" onClick={() => show(true)}>
      <PlusIcon />
      {m.evs_create()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.evs_title()}
        actions={
          <>
            <Refresh refresh={refresh} />
            <div className="hidden sm:contents">{add}</div>
          </>
        }
      />
      <Block>
        <Card>
          {data.items.length ? (
            <>
              <Toolbar
                inset
                search={q}
                onSearch={(v) => {
                  search(v);
                  move(0);
                }}
                placeholder={m.evs_look()}
                actions={filters()}
              />
              {plans.length ? (
                <CardBody>
                  <ul className="divide-y">
                    {plans.slice(offset, offset + 20).map((h) => (
                      <li
                        key={h.id}
                        className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm"
                      >
                        <div className="min-w-0 wrap-anywhere">
                          <div className="flex flex-wrap items-center gap-2">
                            <strong>{h.title}</strong>
                            <Badge tone={h.stage === "draft" ? "warning" : "neutral"}>
                              {stage[h.stage]()}
                            </Badge>
                          </div>
                          <p className="mt-1 text-muted-foreground tabular-nums">
                            {dates(h)} / {count(h)} {m.evs_registered().toLowerCase()}
                          </p>
                        </div>
                        <Button onClick={() => open(h.id)}>{m.evs_read()}</Button>
                      </li>
                    ))}
                  </ul>
                  {can.create && <CalendarLink unit={unit} day={data.today} />}
                </CardBody>
              ) : (
                <EmptyState title={m.evs_no_match()} icon={calendarIcon} />
              )}
              <Pager
                previous={offset ? () => move(offset - 20) : undefined}
                next={offset + 20 < plans.length ? () => move(offset + 20) : undefined}
              />
            </>
          ) : (
            <EmptyState
              title={m.evs_empty()}
              description={can.create ? m.evs_calendar_hint() : undefined}
              icon={calendarIcon}
              action={calendarLink()}
            />
          )}
        </Card>
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {creating && (
        <Plan
          unit={unit}
          data={data}
          onSaved={(result) => {
            toast.success(m.evs_plan_saved());
            refresh();
            open(result.id);
          }}
          onClose={() => show(false)}
        />
      )}
    </Page>
  );
}
type Section = "plan" | "participants" | "report";
function primary(
  tab: Section,
  allow: ReturnType<typeof available>,
  edit: (v: Change) => void,
  show: (v: boolean) => void,
) {
  if (allow.approve)
    return (
      <Button variant="primary" onClick={() => edit({ kind: "approve" })}>
        <CheckIcon />
        {m.evs_approve()}
      </Button>
    );
  if (allow.edit)
    return (
      <Button variant="primary" onClick={() => show(true)}>
        <PencilSimpleIcon />
        {m.evs_edit()}
      </Button>
    );
  if (tab === "participants" && allow.book)
    return (
      <Button variant="primary" onClick={() => edit({ kind: "pupil" })}>
        <PlusIcon />
        {m.evs_permit()}
      </Button>
    );
  if (tab === "report" && allow.report)
    return (
      <Button variant="primary" onClick={() => edit({ kind: "report" })}>
        <CheckIcon />
        {m.evs_report_save()}
      </Button>
    );
  return null;
}
function initial(desk: ProgrammeDesk, can: Grants): Section {
  if (desk.report) return "report";
  if (desk.head.stage !== "open") return "plan";
  if (can.task && desk.plan.tasks.some((t, i) => t.staffId === desk.me && !desk.done[i]))
    return "plan";
  return can.book || available(desk, can).mark ? "participants" : "plan";
}
function Detail({ unit, can, open, refresh, data, desk }: Navigation & { desk: ProgrammeDesk }) {
  const [tab, set] = useState<Section>(() => initial(desk, can));
  const [action, edit] = useState<Change>(),
    [editing, show] = useState(false);
  const allow = available(desk, can);
  const save = (msg: string) => {
    toast.success(msg);
    edit(undefined);
    show(false);
    refresh();
  };
  const props = { unit, desk, allow, edit, save };
  const main = primary(tab, allow, edit, show);
  return (
    <Page>
      <PageHeader
        title={m.evs_title()}
        actions={
          <>
            <Button onClick={() => open()}>
              <ArrowLeftIcon />
              {m.evs_return()}
            </Button>
            <Refresh refresh={refresh} />
            <div className="hidden sm:contents">{main}</div>
          </>
        }
      />
      <Block>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="min-w-0 wrap-anywhere">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="font-semibold">{desk.head.title}</h2>
              <Badge>{stage[desk.head.stage]()}</Badge>
            </div>
            <p className="mt-1 text-sm text-muted-foreground tabular-nums">
              {dates(desk.head)} / {desk.plan.venue}
            </p>
          </div>
        </div>
        {desk.reason && <p className="text-sm wrap-anywhere">{desk.reason}</p>}
        {desk.changed && (
          <p role="alert" className="text-sm text-warning-ink">
            {m.evs_change()}
          </p>
        )}
      </Block>
      <Block>
        <Segmented
          label={m.evs_title()}
          value={tab}
          onChange={set}
          options={[
            { value: "plan", label: m.evs_plan() },
            { value: "participants", label: m.evs_participants() },
            { value: "report", label: m.evs_report() },
          ]}
        />
      </Block>
      <Block>
        {tab === "plan" && <Planning {...props} />}
        {allow.cancel && tab === "plan" && (
          <div className="mt-3">
            <Button onClick={() => edit({ kind: "cancel" })}>{m.evs_cancel()}</Button>
          </div>
        )}
        {tab === "participants" && (
          <Card>
            {can.book && (
              <CardBody>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-sm font-medium tabular-nums">
                    {m.evs_registered()} {count(desk.head)}
                  </span>
                  {allow.book && (
                    <Button onClick={() => edit({ kind: "guest" })}>{m.evs_guest()}</Button>
                  )}
                  {desk.head.seats === desk.head.capacity && <Badge>{m.evs_full()}</Badge>}
                </div>
              </CardBody>
            )}
            <Roll {...props} />
          </Card>
        )}
        {tab === "report" && <Summary {...props} />}
      </Block>
      {main && <ActionDock>{main}</ActionDock>}
      {action && (
        <Changes
          unit={unit}
          desk={desk}
          action={action}
          close={() => edit(undefined)}
          saved={save}
        />
      )}
      {editing && (
        <Plan
          unit={unit}
          data={data}
          desk={desk}
          onClose={() => show(false)}
          onSaved={() => save(m.evs_plan_saved())}
        />
      )}
    </Page>
  );
}
function Plans(props: Props) {
  const { unit, account } = props;
  const [id, open] = useState<string>();
  const client = useQueryClient();
  const key = ["events", unit, account];
  const refresh = () => void client.invalidateQueries({ queryKey: key });
  const list = useQuery({
    queryKey: [...key, "list"],
    queryFn: events(unit).list,
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  const record = useQuery({
    queryKey: [...key, id],
    queryFn: () => events(unit).detail(id!),
    enabled: !!id,
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  return (
    <ListState query={list} explain={errorMessage}>
      {(data) =>
        id ? (
          <ListState query={record} explain={errorMessage}>
            {(desk) => <Detail {...{ ...props, open, refresh, data, desk }} />}
          </ListState>
        ) : (
          <List {...{ ...props, open, refresh, data }} />
        )
      }
    </ListState>
  );
}
export function EventPage({ unit, ...props }: Omit<Props, "unit"> & { unit: string | null }) {
  return unit ? (
    <Plans key={unit + props.account} unit={unit} {...props} />
  ) : (
    <PickUnit title={m.evs_title()} />
  );
}
