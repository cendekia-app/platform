import type {
  RiderMark,
  Riding,
  ShuttleList,
  ShuttlePlan,
  ShuttleRoute,
} from "@cendekia/api-client/transport";
import { formatNumber, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import {
  ArrowLeftIcon,
  ArrowCounterClockwiseIcon,
  BusIcon,
  CheckIcon,
  PencilSimpleIcon,
} from "@phosphor-icons/react";
import { useState } from "react";

import { FormError, errorMessage, isClientError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { useMyStaffId } from "~/hooks/use-my-staff-id";
import { shortPlainDay } from "~/lib/day-text";

import { dispatch } from "../api/journeys";
import { usePassengers } from "../hooks/use-passengers";
import { remaining, status } from "../model/manifest";
import type { Grants } from "./routes-page";

export const expired = (p: ShuttlePlan, day: string) =>
  [p.inspection, p.registration, p.licence].some((x) => x < day);
type Props = {
  unit: string;
  account?: string;
  can: Grants;
  route: ShuttleRoute;
  data: ShuttleList;
  back: () => void;
  edit: () => void;
  refresh: (text: string) => void;
};
type Queue = ReturnType<typeof usePassengers>;
type Event = RiderMark["event"];
const events = {
  board: m.trs_board,
  alight: m.trs_alight,
  absent: m.trs_absent,
  reset: m.trs_reset,
};
const statuses = {
  aboard: m.trs_aboard,
  waiting: m.trs_waiting,
  absent: m.trs_absent,
  alighted: m.trs_alighted,
};
const nameOf = (data: ShuttleList, id: string) =>
  data.pupils.find((p) => p.id === id)?.name ?? m.trs_missing();

function Sync({ queue: q, data }: { queue: Queue; data: ShuttleList }) {
  return (
    <div className="grid gap-2 text-sm" aria-live="polite">
      {q.volatile && <p role="alert">{m.trs_storage()}</p>}
      {!q.online && <p>{m.trs_offline()}</p>}
      {!!q.pending?.length && (
        <Badge tone="warning">{m.trs_sync({ n: formatNumber(q.pending.length) })}</Badge>
      )}
      {!!q.fault && (
        <div role="alert" className="grid gap-2">
          <p className="text-destructive-ink">{errorMessage(q.fault)}</p>
          {q.pending?.map(({ key, mark }) => (
            <p key={key}>
              {nameOf(data, mark.studentId)}, {events[mark.event]()}{" "}
              {formatTime(new Date(mark.observed))}
            </p>
          ))}
          <div className="flex flex-wrap gap-2">
            <Button onClick={q.retry}>{m.trs_retry()}</Button>
            {isClientError(q.fault) && (
              <Button
                onClick={() => {
                  if (window.confirm(m.trs_discard_confirm())) q.discard();
                }}
              >
                {m.trs_discard()}
              </Button>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

function Actions({ p, queue: q }: { p: Riding; queue: Queue }) {
  const press = (event: Event) => (
    <Button disabled={q.busy} onClick={() => void q.add(p.studentId, event)}>
      {event === "reset" && <ArrowCounterClockwiseIcon />}
      {events[event]()}
    </Button>
  );
  const state = status(p);
  return (
    <div className="flex flex-wrap items-center gap-2">
      {state === "waiting" ? (
        <>
          {press("board")}
          {press("absent")}
        </>
      ) : (
        <>
          {state === "aboard" && press("alight")}
          {press("reset")}
        </>
      )}
    </div>
  );
}

function Passengers({
  queue: q,
  data,
  record,
}: {
  queue: Queue;
  data: ShuttleList;
  record: boolean;
}) {
  const { trip, plan } = q.current;
  const [filter, search] = useState("");
  const stops = trip?.direction === "home" ? plan.riders.toReversed() : plan.riders;
  const shown = stops.filter((r) =>
    (nameOf(data, r.studentId) + " " + r.stop).toLowerCase().includes(filter.toLowerCase().trim()),
  );
  return (
    <Card>
      <CardHeader title={m.trs_riders()} />
      <CardBody>
        <div className="grid gap-3">
          {record && <p className="text-sm text-muted-foreground">{m.trs_handover()}</p>}
          {stops.length > 5 && (
            <Input
              type="search"
              aria-label={m.trs_filter()}
              placeholder={m.trs_filter()}
              value={filter}
              onChange={(e) => search(e.currentTarget.value)}
            />
          )}
          {!shown.length && <p>{m.trs_no_pupil()}</p>}
          <ul className="divide-y">
            {shown.map((r) => {
              const p = trip?.roll.find((row) => row.studentId === r.studentId);
              const name = nameOf(data, r.studentId);
              return (
                <li
                  key={r.studentId}
                  aria-label={name}
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                >
                  <div className="grid min-w-0 gap-1 wrap-anywhere">
                    <strong className="font-medium">{name}</strong>
                    <span className="text-sm text-muted-foreground">{r.stop}</span>
                    {p && (
                      <div className="flex flex-wrap items-center gap-2 text-sm tabular-nums">
                        <Badge
                          tone={
                            status(p) === "aboard"
                              ? "info"
                              : status(p) === "waiting"
                                ? "warning"
                                : "neutral"
                          }
                        >
                          {statuses[status(p)]()}
                        </Badge>
                        {p.aboard && formatTime(new Date(p.aboard))}
                        {p.alighted && " – " + formatTime(new Date(p.alighted))}
                        {q.pending?.some((item) => item.mark.studentId === r.studentId) && (
                          <span>{m.trs_pending()}</span>
                        )}
                      </div>
                    )}
                  </div>
                  {record && p && <Actions p={p} queue={q} />}
                </li>
              );
            })}
          </ul>
        </div>
      </CardBody>
    </Card>
  );
}

function Vehicle({ data, route }: { data: ShuttleList; route: ShuttleRoute }) {
  const p = route.plan;
  const person = (id: string) => data.staff.find((s) => s.id === id)?.name ?? m.prc_no_staff();
  const date = (s: string) => (
    <span className={s < data.day ? "text-destructive-ink" : undefined}>{shortPlainDay(s)}</span>
  );
  return (
    <Card>
      <CardHeader title={p.plate} />
      <CardBody>
        <Facts
          items={[
            {
              label: m.trs_provider(),
              value: { school: m.trs_school, hired: m.trs_hired, municipal: m.trs_municipal }[
                p.provider
              ](),
            },
            { label: m.trs_driver(), value: person(p.driverId) },
            { label: m.trs_attendant(), value: person(p.attendantId) },
            {
              label: m.trs_seats(),
              value: m.trs_occupancy({
                n: formatNumber(p.riders.length),
                seats: formatNumber(p.seats),
              }),
            },
            { label: m.trs_registration(), value: date(p.registration) },
            { label: m.trs_inspection(), value: date(p.inspection) },
            { label: m.trs_licence(), value: date(p.licence) },
          ]}
        />
        {expired(p, data.day) && (
          <p className="mt-3 text-sm text-destructive-ink">{m.trs_check_expiry()}</p>
        )}
      </CardBody>
    </Card>
  );
}

type Action = "start" | "finish" | "archive";
function Confirm({
  unit,
  route,
  action,
  close,
  done,
}: {
  unit: string;
  route: ShuttleRoute;
  action: Action;
  close: () => void;
  done: (s: string) => void;
}) {
  const label = { start: m.trs_depart, finish: m.trs_finish, archive: m.trs_archive }[action]();
  const about = {
    start: m.trs_check_first(),
    finish: m.trs_inspect(),
    archive: m.trs_archive_about({ route: route.plan.label }),
  };
  return (
    <FormDialog
      title={label}
      description={about[action]}
      submit={label}
      onClose={close}
      send={(key, form) => {
        const api = dispatch(unit);
        if (action === "archive") return api.save(key, { ...route.plan, archived: true }, route);
        if (action === "start")
          return api.start(key, route, form.get("direction") === "home" ? "home" : "school");
        if (!form.has("swept")) throw new FormError(m.trs_inspect());
        return api.finish(key, route);
      }}
      onSaved={() =>
        done({ start: m.trs_began, archive: m.trs_saved, finish: m.trs_confirmed }[action]())
      }
    >
      {() =>
        action === "start" ? (
          <Field label={m.trs_direction()}>
            <Select
              name="direction"
              defaultValue="school"
              options={[
                { value: "school", label: m.trs_to_school() },
                { value: "home", label: m.trs_to_home() },
              ]}
            />
          </Field>
        ) : action === "finish" ? (
          <label className="flex items-start gap-3 text-sm">
            <Checkbox name="swept" />
            {m.trs_swept()}
          </label>
        ) : null
      }
    </FormDialog>
  );
}

function nextStep(q: Queue, day: string, can: Grants) {
  const { plan, trip } = q.current;
  if (trip && !trip.finished) return can.finish && remaining(trip.roll).clear ? "finish" : null;
  return can.start && !plan.archived && !expired(plan, day) ? "start" : null;
}
function needsSync(q: Queue) {
  return !q.online || !!q.pending?.length || q.volatile;
}
function commandBar(q: Queue, data: ShuttleList, can: Grants, ask: (action: Action) => void) {
  const step = nextStep(q, data.day, can);
  const ready = q.pending?.length === 0 && !q.busy && q.online;
  if (!step && !needsSync(q)) return null;

  return (
    <div className="sticky bottom-0 grid gap-2 rounded-2xl bg-card p-4 ring-hairline sm:flex sm:items-center sm:justify-between">
      <Sync data={data} queue={q} />
      {step && !q.online && <p>{m.trs_offline_start()}</p>}
      {ready && step === "start" && (
        <Button variant="primary" onClick={() => ask("start")}>
          <BusIcon />
          {m.trs_depart()}
        </Button>
      )}
      {ready && step === "finish" && (
        <Button variant="primary" onClick={() => ask("finish")}>
          <CheckIcon />
          {m.trs_sweep()}
        </Button>
      )}
    </div>
  );
}
function backAction(goBack: () => void) {
  return (
    <Button onClick={goBack}>
      <ArrowLeftIcon />
      {m.trs_back()}
    </Button>
  );
}
function TripStatus({ trip }: { trip: NonNullable<ShuttleRoute["trip"]> }) {
  const active = !trip.finished;
  const count = remaining(trip.roll);
  return (
    <Card>
      <CardHeader title={trip.direction === "school" ? m.trs_to_school() : m.trs_to_home()} />
      <CardBody>
        <div className="grid gap-2 text-sm">
          <span>
            {shortPlainDay(trip.day)}, {formatTime(new Date(trip.began))}
          </span>
          {active ? (
            <>
              <Facts
                items={[
                  { label: m.trs_waiting(), value: formatNumber(count.waiting) },
                  {
                    label: m.trs_aboard(),
                    value: formatNumber(count.aboard),
                    strong: true,
                  },
                ]}
              />
              {count.clear && <p>{m.trs_clear()}</p>}
            </>
          ) : (
            <span>
              <Badge tone="success">{m.trs_ended()}</Badge>
            </span>
          )}
        </div>
      </CardBody>
    </Card>
  );
}
function allowMark(q: Queue, active: boolean, canMark: boolean) {
  return active && canMark && !!q.pending && !isClientError(q.fault);
}
function leave(q: Queue, back: () => void) {
  if (!q.pending?.length || window.confirm(m.trs_leave())) back();
}
export function RouteDetail({ unit, account, route, data, can, back, edit, refresh }: Props) {
  const { staffId } = useMyStaffId(unit);
  const own = !!account && route.plan.attendantId === staffId;
  const writer = own && can.mark;
  const q = usePassengers(account ?? "", unit, route, writer);
  const [action, ask] = useState<Action>();
  const { plan, trip } = q.current;
  const active = !!trip && !trip.finished;
  const record = allowMark(q, active, writer);
  return (
    <Page>
      <PageHeader title={plan.label} actions={backAction(() => leave(q, back))} />
      <Block className="grid items-start gap-3 lg:grid-cols-12">
        <div className="grid min-w-0 gap-3 lg:col-span-4">
          {trip && <TripStatus trip={trip} />}
          <div className={active ? "hidden lg:contents" : "contents"}>
            <Vehicle data={data} route={route} />
          </div>
          {!active && can.update && (
            <div className="flex flex-wrap gap-2">
              <Button onClick={edit}>
                <PencilSimpleIcon />
                {plan.archived ? m.trs_restore() : m.trs_edit()}
              </Button>
              {!plan.archived && <Button onClick={() => ask("archive")}>{m.trs_archive()}</Button>}
            </div>
          )}
        </div>
        <div className="grid min-w-0 gap-3 lg:col-span-8">
          <Passengers data={data} queue={q} record={record} />
          {active && (
            <div className="lg:hidden">
              <Vehicle data={data} route={route} />
            </div>
          )}
        </div>
      </Block>
      {own && commandBar(q, data, can, ask)}
      {action && (
        <Confirm
          action={action}
          unit={unit}
          route={route}
          close={() => ask(undefined)}
          done={(message) => {
            ask(undefined);
            refresh(message);
          }}
        />
      )}
    </Page>
  );
}
