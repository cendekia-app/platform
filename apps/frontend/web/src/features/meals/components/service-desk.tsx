import type { MealWeek, MealService, MealGroup } from "@cendekia/api-client/meals";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ArrowLeftIcon,
  ArrowClockwiseIcon,
  CheckIcon,
  CopyIcon,
  ClipboardTextIcon,
  PencilSimpleIcon,
  PrinterIcon,
} from "@phosphor-icons/react";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { printTable } from "~/components/data-transfer/export-menu";
import { Pager } from "~/components/directory/directory-card";

import { actions, type Rights, serviceStatus, statement } from "../model/portions";
import { Close, HandOver } from "./actions";
import { describe, sourceText, when } from "./fields";
import { useAllergies } from "./private-check";
import { Receipt } from "./receipt";

const stages = {
  planned: m.mls_planned,
  serving: m.mls_serving,
  stopped: m.mls_stopped,
  complete: m.mls_complete,
  closed: m.mls_closed,
  returned: m.mls_returned,
  cancelled: m.mls_cancelled,
};
export function Status({ service }: { service: MealService }) {
  const status = serviceStatus(service);
  return (
    <Badge
      tone={
        status === "stopped" || status === "returned"
          ? "danger"
          : status === "closed"
            ? "success"
            : "neutral"
      }
    >
      {stages[status]()}
    </Badge>
  );
}

function lines(s: MealService) {
  const { plan, closing: c } = s;
  const { planned } = statement(s);
  return [
    [m.mls_date(), when(plan)],
    [m.mls_source(), sourceText(plan)],
    [m.mls_menu(), plan.menu],
    ...(plan.alternative ? [[m.mls_alt(), plan.alternative]] : []),
    [m.mls_status(), stages[serviceStatus(s)]()],
    [m.mls_plan(), describe(planned)],
    ...inspection(s),
    ...(c
      ? [
          [m.mls_returns(), c.returns],
          [m.mls_follow(), c.followUp],
        ]
      : []),
  ];
}
function inspection(s: MealService) {
  const { receipt: r } = s;
  if (!r) return [];
  const { arrived, rejected, served, left } = statement(s);
  return [
    [m.mls_at(), r.time.replace(":", ".")],
    ...(r.reference ? [[m.mls_note(), r.reference]] : []),
    [m.mls_condition(), r.packaging],
    [m.mls_notes(), r.notes],
    [m.mls_decision(), r.check === "pass" ? m.mls_pass() : m.mls_stop()],
    [m.mls_arrived(), describe(arrived)],
    [m.mls_rejected(), describe(rejected)],
    [m.mls_served(), describe(served)],
    [m.mls_left(), describe(left)],
  ];
}
function Report({ s }: { s: MealService }) {
  const details = lines(s);
  return (
    <Card>
      <CardBody>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="font-medium">{m.mls_report()}</h2>
          <Button
            onClick={() =>
              printTable(m.mls_report(), {
                header: [m.mls_report(), m.mls_title()],
                rows: [
                  ...details,
                  ...s.groups.map((g, i) => [
                    g.name,
                    m.mls_plan() +
                      " " +
                      describe(s.plan.classes[i]!.count) +
                      " / " +
                      m.mls_served() +
                      " " +
                      (g.served ? describe(g.served) : "—"),
                  ]),
                ],
              })
            }
          >
            <PrinterIcon />
            {m.mls_print()}
          </Button>
        </div>
        <dl className="mt-4 grid gap-3 text-sm tabular-nums sm:grid-cols-2">
          {details.map(([k, v]) => (
            <div key={k} className="min-w-0 wrap-anywhere">
              <dt className="text-muted-foreground">{k}</dt>
              <dd>{v}</dd>
            </div>
          ))}
        </dl>
      </CardBody>
    </Card>
  );
}

type Props = {
  unit: string;
  can: Rights;
  data: MealWeek;
  service: MealService;
  back: () => void;
  edit: (copy: boolean) => void;
  refresh: () => void;
};
type Modal = "cancel" | "finish" | "receive" | MealGroup;

function Handoffs({
  s,
  allowed,
  check,
  give,
}: {
  s: MealService;
  allowed: ReturnType<typeof actions>;
  check: (group: MealGroup) => void;
  give: (group: MealGroup) => void;
}) {
  const [q, find] = useState(""),
    [view, switchTo] = useState<"all" | "waiting">("all"),
    [offset, move] = useState(0);
  const rows = s.groups
    .map((g, i) => ({ g, plan: s.plan.classes[i]!.count }))
    .filter(
      ({ g }) =>
        (view === "all" || !g.served) && g.name.toLowerCase().includes(q.toLowerCase().trim()),
    );
  const filters = useMemo(
    () =>
      allowed.distribute ? (
        <Segmented
          label={m.mls_handoff()}
          value={view}
          onChange={(v) => {
            switchTo(v);
            move(0);
          }}
          options={[
            { value: "all", label: m.mls_all() },
            { value: "waiting", label: m.mls_waiting() },
          ]}
        />
      ) : undefined,
    [allowed.distribute, view],
  );
  const start = offset >= rows.length ? 0 : offset;
  return (
    <Card>
      <CardBody>
        <h2 className="font-medium">{m.mls_class()}</h2>
        {(s.groups.length > 6 || (s.groups.length > 1 && allowed.distribute)) && (
          <Toolbar
            search={q}
            placeholder={m.mls_find()}
            onSearch={(v) => {
              find(v);
              move(0);
            }}
            filters={filters}
          />
        )}
        <ul className="divide-y text-sm tabular-nums">
          {rows.slice(start, start + 20).map(({ g, plan }) => (
            <li key={g.group} className="flex flex-wrap items-center justify-between gap-3 py-3">
              <div className="min-w-0 space-y-1 wrap-anywhere">
                <strong>{g.name}</strong>
                <p className="text-muted-foreground">
                  {m.mls_plan()} / {describe(plan)}
                </p>
                {g.served && (
                  <p>
                    {m.mls_served()} / {describe(g.served)}
                  </p>
                )}
              </div>
              <div className="flex flex-wrap gap-2">
                {allowed.allergies && !g.served && (
                  <Button onClick={() => check(g)}>{m.mls_audit()}</Button>
                )}
                {allowed.distribute && (
                  <Button onClick={() => give(g)}>
                    {g.served ? m.mls_correct() : m.mls_give()}
                  </Button>
                )}
              </div>
            </li>
          ))}
        </ul>
        {!rows.length && (
          <p className="py-4 text-sm">{q ? m.mls_no_match() : m.mls_all_classes()}</p>
        )}
      </CardBody>
      <Pager
        previous={start ? () => move(start - 20) : undefined}
        next={start + 20 < rows.length ? () => move(start + 20) : undefined}
      />
    </Card>
  );
}

function Board({ service: s }: { service: MealService }) {
  const { planned, left } = statement(s);
  const showLeft = s.receipt?.check === "pass";
  const amount = showLeft ? left : planned;
  return (
    <Card>
      <CardBody>
        <div className="space-y-3 text-sm wrap-anywhere">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="font-semibold">{when(s.plan)}</h2>
            <Status service={s} />
          </div>
          <p>{sourceText(s.plan)}</p>
          {!s.cancellation && s.receipt?.check !== "stop" && (
            <div className="rounded-lg bg-subtle p-3">
              <h3 className="mb-2 font-medium">{showLeft ? m.mls_left() : m.mls_plan()}</h3>
              <dl className="grid grid-cols-2 gap-3 tabular-nums">
                {(["regular", "special"] as const).map((k) => (
                  <div key={k}>
                    <dt className="text-muted-foreground">
                      {k === "regular" ? m.mls_regular() : m.mls_special()}
                    </dt>
                    <dd className="text-xl font-semibold">{formatNumber(amount[k])}</dd>
                  </div>
                ))}
              </dl>
            </div>
          )}
          <p>{s.plan.menu}</p>
          {s.plan.alternative && (
            <p>
              {m.mls_alt()} / {s.plan.alternative}
            </p>
          )}
          {s.cancellation && <p>{s.cancellation.reason}</p>}
          {s.receipt?.check === "stop" && <p className="font-medium">{m.mls_stopped_hint()}</p>}
          {s.receipt && (
            <details>
              <summary className="cursor-pointer">{m.mls_check()}</summary>
              <dl className="mt-2 space-y-2">
                {inspection(s).map(([k, v]) => (
                  <div key={k}>
                    <dt className="text-muted-foreground">{k}</dt>
                    <dd>{v}</dd>
                  </div>
                ))}
              </dl>
            </details>
          )}
        </div>
      </CardBody>
    </Card>
  );
}

function DutyHint({ service, data }: Pick<Props, "service" | "data">) {
  if (service.closing || service.cancellation) return null;
  const mine = service.duty === data.me;
  if (mine && service.plan.day === data.today) return null;
  return <p className="text-sm text-muted-foreground">{mine ? m.mls_not_today() : m.mls_duty()}</p>;
}

export function ServiceDesk({ unit, can, data, service, back, refresh, edit }: Props) {
  const [modal, show] = useState<Modal>();
  const { open, dialog } = useAllergies(unit, service.id);
  const close = () => show(undefined);
  const done = (message: string) => {
    close();
    toast.success(message);
    refresh();
  };
  const props = { unit, service, close, done };
  const allowed = actions(service, data.today, data.me, can);
  const action = allowed.receive ? (
    <Button variant="primary" onClick={() => show("receive")}>
      <ClipboardTextIcon />
      {m.mls_receive()}
    </Button>
  ) : allowed.finish ? (
    <Button variant="primary" onClick={() => show("finish")}>
      <CheckIcon />
      {m.mls_finish()}
    </Button>
  ) : null;
  return (
    <Page>
      <PageHeader
        title={m.mls_handoff()}
        actions={
          <>
            <Button onClick={back}>
              <ArrowLeftIcon />
              {m.mls_week()}
            </Button>
            <Button onClick={refresh}>
              <ArrowClockwiseIcon />
              {m.mls_refresh()}
            </Button>
            <div className="hidden sm:contents">{action}</div>
          </>
        }
      />
      <Block>
        <div className="grid items-start gap-3 lg:grid-cols-12">
          <div className="space-y-3 lg:col-span-5">
            {service.closing ? <Report s={service} /> : <Board service={service} />}
            {can.create && !allowed.finish && <DutyHint service={service} data={data} />}
            <div className="flex flex-wrap gap-2">
              {allowed.revise && (
                <Button onClick={() => edit(false)}>
                  <PencilSimpleIcon />
                  {m.mls_edit()}
                </Button>
              )}
              {can.create && (
                <Button onClick={() => edit(true)}>
                  <CopyIcon />
                  {m.mls_copy()}
                </Button>
              )}
              {allowed.cancel && <Button onClick={() => show("cancel")}>{m.mls_cancel()}</Button>}
            </div>
          </div>
          <div className="lg:col-span-7">
            <Handoffs s={service} allowed={allowed} check={open} give={show} />
          </div>
        </div>
      </Block>
      {action && <ActionDock>{action}</ActionDock>}
      {allowed.allergies && dialog}
      {modal === "receive" && <Receipt {...props} />}
      {typeof modal === "object" && <HandOver {...props} group={modal} />}
      {(modal === "cancel" || modal === "finish") && <Close {...props} kind={modal} />}
    </Page>
  );
}
