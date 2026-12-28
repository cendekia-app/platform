import type { Dormitories, Holiday, ResidentLeaves } from "@cendekia/api-client/boarding";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PencilSimpleIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ComponentProps, useMemo, useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { holidaySpan, pickupLine } from "~/lib/boarding-leave";
import { longDay, momentText } from "~/lib/day-text";

import { boardingApi, keys, leavesQuery } from "../hooks/boarding-api";
import { sleepersOf } from "../model/beds";
import {
  holidayFigures,
  type HolidayView,
  holidayViews,
  type Homegoer,
  homegoersOf,
  mayGoHome,
  viewOf,
} from "../model/holidays";
import { HolidayDialog } from "./holiday-dialog";
import { HolidayBadge } from "./holidays-card";
import { HomewardDialog } from "./homeward-dialog";
import { LeaveSheet } from "./leave-sheet";
import type { LeaveAccess } from "./leaves-page";

type Props = { unit: string; id: string; can: LeaveAccess; onBack: () => void };

/** One holiday: who has not gone, who is away and who is back (0063 UX-006). */
export function HolidayPage(props: Props) {
  const { unit, id, onBack } = props;
  const leaves = useQuery(leavesQuery(unit));
  const dormitories = useQuery({
    queryKey: keys.dormitories(unit),
    queryFn: () => boardingApi.dormitories(unit),
  });
  const holiday = leaves.data?.holidays.find((one) => one.id === id);
  if (leaves.data && dormitories.data && holiday)
    return (
      <OpenHoliday {...props} {...{ holiday }} leaves={leaves.data} houses={dormitories.data} />
    );
  if (leaves.data && !holiday)
    return (
      <Page>
        <PageHeader
          title={
            <BackTitle back={m.hol_back()} onBack={onBack}>
              {m.brd_holiday()}
            </BackTitle>
          }
        />
        <Block>
          <Card>
            <EmptyState title={m.hol_gone()} />
          </Card>
        </Block>
      </Page>
    );
  return (
    <LoadingPage
      query={leaves.data ? dormitories : leaves}
      title={m.brd_holiday()}
      back={m.hol_back()}
      onBack={onBack}
    />
  );
}

type Asked =
  | { ask: "change" | "cancel" }
  | { ask: "go" | "leave"; pupil: Homegoer }
  | { ask: "group" | "home"; ids: string[] };

type OpenProps = Props & { holiday: Holiday; leaves: ResidentLeaves; houses: Dormitories };

function OpenHoliday({ unit, can, onBack, holiday, leaves, houses }: OpenProps) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const { items, today } = leaves;
  const pupils = useMemo(
    () =>
      homegoersOf(holiday, sleepersOf(houses.items), items, ({ dormitory, room }) =>
        m.dorm_add_to({ dormitory: dormitory.name, room: room.name }),
      ),
    [holiday, houses, items],
  );
  const { used } = holidayFigures(holiday, items, today);
  const close = () => ask(undefined);
  const refresh = () => client.invalidateQueries({ queryKey: keys.all(unit) });
  const settle = (text: string) => {
    void refresh();
    toast.success(text);
    close();
  };
  const homes = houses.items.filter(({ id }) => holiday.dormitoryIds.includes(id));
  const facts = [
    { label: m.hol_span(), value: holidaySpan(holiday) },
    { label: m.hol_dormitories(), value: homes.map(({ name }) => name).join(", ") },
    { label: m.hol_message(), value: holiday.message },
  ].filter(({ value }) => value !== "");
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.hol_back()} onBack={onBack}>
            {holiday.name}
          </BackTitle>
        }
        meta={[<HolidayBadge key="standing" {...{ holiday, leaves }} />]}
        actions={can.holiday && <HolidayActions onAsk={ask} cancels={!used} />}
      />
      <Block>
        <Card>
          <div className="px-5 py-3">
            <Facts items={facts} />
          </div>
        </Card>
      </Block>
      <Block>
        <Card>
          <Pupils {...{ pupils, holiday, today }} passes={can.pass} onAsk={ask} />
        </Card>
      </Block>
      {asked?.ask === "change" && (
        <HolidayDialog
          {...{ unit, today, holiday }}
          onSaved={() => settle(m.hol_saved())}
          onClose={close}
        />
      )}
      {asked?.ask === "cancel" && (
        <AskDialog
          title={m.hol_cancel_ask()}
          about={m.hol_cancel_about()}
          action={m.hol_cancel()}
          send={() => boardingApi.callOff(unit, holiday)}
          onDone={() => {
            settle(m.hol_cancelled());
            onBack();
          }}
          onClose={close}
        />
      )}
      {asked?.ask === "go" && (
        <HomewardDialog
          {...{ unit, pupil: asked.pupil }}
          holiday={holiday.id}
          onSaved={() => settle(m.hol_go_done({ name: asked.pupil.name }))}
          onClose={close}
        />
      )}
      {asked?.ask === "leave" && asked.pupil.leave && (
        <LeaveSheet
          {...{ unit, today, can }}
          leave={asked.pupil.leave}
          onSaved={settle}
          onClose={close}
        />
      )}
      {(asked?.ask === "group" || asked?.ask === "home") && (
        <Together
          {...{ unit, holiday: holiday.id, ids: asked.ids }}
          back={asked.ask === "home"}
          onDone={settle}
          onClose={() => {
            // A long list goes in parts, so some may be recorded before a refusal.
            void refresh();
            close();
          }}
        />
      )}
    </Page>
  );
}

function HolidayActions({
  cancels,
  onAsk,
}: {
  /** Nobody has used it yet, so it can still be called off. */
  cancels: boolean;
  onAsk: (asked: Asked) => void;
}) {
  return (
    <>
      {cancels && (
        <Button
          variant="ghost"
          className="pointer-coarse:min-h-11"
          onClick={() => onAsk({ ask: "cancel" })}
        >
          {m.hol_cancel()}
        </Button>
      )}
      <Button className="pointer-coarse:min-h-11" onClick={() => onAsk({ ask: "change" })}>
        <PencilSimpleIcon aria-hidden />
        {m.hol_change()}
      </Button>
    </>
  );
}

/** Asks once before many pupils are recorded at a time. */
function Together({
  unit,
  holiday,
  ids,
  back,
  onDone,
  onClose,
}: {
  unit: string;
  holiday: string;
  ids: string[];
  back: boolean;
  onDone: (text: string) => void;
  onClose: () => void;
}) {
  const count = formatNumber(ids.length);
  return (
    <AskDialog
      title={back ? m.hol_home_ask({ count }) : m.hol_group_ask({ count })}
      about={back ? m.hol_home_about() : m.hol_group_about()}
      action={back ? m.lvo_return() : m.hol_go()}
      send={() => boardingApi[back ? "homeAgain" : "goTogether"](unit, holiday, ids)}
      onDone={() => onDone(back ? m.hol_home_done({ count }) : m.hol_group_done({ count }))}
      onClose={onClose}
    />
  );
}

const viewNames: Record<HolidayView, () => string> = {
  belum: m.hol_view_waiting,
  pulang: m.hol_view_away,
  kembali: m.hol_view_home,
};
const nobody: Record<HolidayView, () => string> = {
  belum: m.hol_none_waiting,
  pulang: m.hol_none_away,
  kembali: m.hol_none_home,
};

const pupil: DataColumn = { label: m.lvo_pupil(), main: true };
const pickup: DataColumn = { label: m.hol_pickup(), width: "w-64", hide: "@2xl" };
const columns: Record<HolidayView, DataColumn[]> = {
  belum: [pupil, { ...pickup, hide: "@md" }],
  pulang: [pupil, pickup, { label: m.brd_went(), width: "w-44", align: "right", strong: true }],
  kembali: [pupil, pickup, { label: m.brd_back(), width: "w-44", align: "right", strong: true }],
};
const step = 50;

function Pupils({
  pupils,
  holiday,
  today,
  passes,
  onAsk,
}: {
  pupils: readonly Homegoer[];
  holiday: Holiday;
  today: string;
  passes: boolean;
  onAsk: (asked: Asked) => void;
}) {
  const [asked, choose] = useState<HolidayView>();
  const [search, type] = useState("");
  const [picked, pick] = useState<Set<string>>(new Set());
  const groups = Map.groupBy(pupils, viewOf);
  const count = (of: HolidayView) => groups.get(of)?.length ?? 0;
  const view = asked ?? firstView(today < dueDay(holiday), count("pulang"));
  const text = search.trim().toLocaleLowerCase("id");
  const found = (groups.get(view) ?? []).filter(({ name, bed }) =>
    `${name} ${bed}`.toLocaleLowerCase("id").includes(text),
  );
  const goes = passes && mayGoHome(holiday, today);
  // A row that moved to another view after a change is no longer picked.
  const ids = found.map(({ id }) => id).filter((id) => picked.has(id));
  const bulk = passes && (view === "pulang" || (view === "belum" && goes));
  const open = (one: Homegoer) => {
    if (view !== "belum") return () => onAsk({ ask: "leave", pupil: one });
    return goes && !one.elsewhere ? () => onAsk({ ask: "go", pupil: one }) : undefined;
  };
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={type}
        placeholder={m.hol_search()}
        status={{
          value: view,
          onChange: (next) => {
            choose(next);
            pick(new Set());
          },
          label: m.hol_views(),
          options: holidayViews.map((value) => ({
            value,
            label: viewNames[value](),
            count: count(value),
          })),
        }}
      />
      {view === "belum" && passes && !goes && firstDay(holiday) > today && (
        <p className="px-4 pb-3 text-sm text-muted-foreground">
          {m.hol_not_yet({ day: longDay(firstDay(holiday)) })}
        </p>
      )}
      <PupilRows
        key={`${view} ${text}`}
        {...{ found, view, open }}
        empty={text ? m.search_select_none() : nobody[view]()}
        {...(bulk && { selected: new Set(ids), onSelect: pick })}
      />
      <BulkBar
        count={bulk ? ids.length : 0}
        onClear={() => pick(new Set())}
        actions={
          <Button
            variant="primary"
            className="pointer-coarse:min-h-11"
            onClick={() => onAsk({ ask: view === "belum" ? "group" : "home", ids })}
          >
            {view === "belum" ? m.hol_go() : m.lvo_return()}
          </Button>
        }
      />
    </>
  );
}

/** Before the end the school looks at who still has to go, after it at who is not back. */
const firstView = (running: boolean, away: number): HolidayView =>
  running || away === 0 ? "belum" : "pulang";

/** The pupils of one view, some at a time. */
function PupilRows({
  found,
  view,
  open,
  empty,
  ...picking
}: {
  found: readonly Homegoer[];
  view: HolidayView;
  open: (one: Homegoer) => (() => void) | undefined;
  /** What to say when nobody is here. */
  empty: string;
} & Pick<ComponentProps<typeof DataList>, "selected" | "onSelect">) {
  const [shown, show] = useState(step);
  return (
    <>
      {found.length === 0 ? (
        <EmptyState title={empty} />
      ) : (
        <DataList
          columns={columns[view]}
          {...picking}
          rows={found.slice(0, shown).map((one) => {
            const onClick = open(one);
            const row = {
              key: one.id,
              cells: cellsOf(one, view),
              unselectable: view === "belum" && !goesAlone(one),
            };
            return onClick ? Object.assign(row, { onClick }) : row;
          })}
        />
      )}
      {found.length > shown && (
        <div className="px-4 pb-4">
          <Button className="pointer-coarse:min-h-11" onClick={() => show(shown + step)}>
            {m.deposit_more()}
          </Button>
        </div>
      )}
    </>
  );
}

const firstDay = ({ from }: Holiday) => formatIsoDate(new Date(from));
const dueDay = ({ dueAt }: Holiday) => formatIsoDate(new Date(dueAt));

/** Only a pupil nobody fetches may leave with a group; anybody else is handed over one by one. */
const goesAlone = ({ leave, elsewhere }: Homegoer) => leave?.company === "alone" && !elsewhere;

function cellsOf(one: Homegoer, view: HolidayView) {
  const { name, bed, leave, elsewhere } = one;
  const fetched = elsewhere ? m.hol_other_leave() : leave ? pickupLine(leave) : m.hol_pickup_none();
  const main = (
    <span key="name" className="flex min-w-0 flex-col gap-0.5">
      {name}
      <span className="font-normal text-muted-foreground">{bed}</span>
      <span
        className={
          view === "belum"
            ? "font-normal text-muted-foreground @md:hidden"
            : "font-normal text-muted-foreground @2xl:hidden"
        }
      >
        {fetched}
      </span>
    </span>
  );
  if (view === "belum") return [main, fetched];
  const moment = (view === "pulang" ? leave?.wentAt : leave?.returnedAt) ?? "";
  return [
    main,
    fetched,
    <span key="moment" className="flex flex-col items-end gap-1">
      {moment && momentText(moment)}
      {leave?.late && <Badge tone="danger">{m.brd_late()}</Badge>}
    </span>,
  ];
}
