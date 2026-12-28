import type { Holiday, ResidentLeave } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  ClockCounterClockwiseIcon,
  HourglassMediumIcon,
  HouseLineIcon,
  PlusIcon,
  SealCheckIcon,
  SignOutIcon,
  WarningCircleIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { leaveKinds, leaveSpan, standingOf } from "~/lib/boarding-leave";

import { keys, leavesQuery } from "../hooks/boarding-api";
import { groupLeaves, type LeaveGroup } from "../model/leaves";
import { HolidayDialog } from "./holiday-dialog";
import { HolidayPage } from "./holiday-page";
import { HolidaysCard } from "./holidays-card";
import { LeaveSheet } from "./leave-sheet";
import { NewLeaveSheet } from "./new-leave-sheet";

export type LeaveAccess = {
  ask: boolean;
  decide: boolean;
  pass: boolean;
  cancel: boolean;
  /** Let whole dormitories go home. */
  holiday: boolean;
};

/** Holidays, who is late, who is outside and what waits for a decision (0063 UX-001). `libur` is the open holiday. */
export function LeavesPage({ unit, can }: { unit: string | null; can: LeaveAccess }) {
  const [holiday, open] = useQueryState("libur", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_boarding_leave()} />;
  if (holiday)
    return (
      <HolidayPage key={holiday} {...{ unit, can, id: holiday }} onBack={() => void open(null)} />
    );
  return <Leaves key={unit} unit={unit} can={can} onOpen={({ id }) => void open(id)} />;
}

const columns: DataColumn[] = [
  { label: m.lvo_pupil(), main: true },
  { label: m.brd_kind(), width: "w-40", hide: "@2xl" },
  { label: m.lvo_when(), width: "w-72", hide: "@xl" },
  { label: m.lvo_status(), width: "w-32", align: "right", strong: true },
];

const heads: Record<LeaveGroup, { title: () => string; icon: ReactNode }> = {
  late: { title: m.lvo_late, icon: <WarningCircleIcon /> },
  outside: { title: m.lvo_outside, icon: <SignOutIcon /> },
  asked: { title: m.lvo_asked, icon: <HourglassMediumIcon /> },
  approved: { title: m.lvo_approved, icon: <SealCheckIcon /> },
  ended: { title: m.lvo_ended, icon: <ClockCounterClockwiseIcon /> },
};

type Asked = "new" | "holiday" | ResidentLeave;

function Leaves({
  unit,
  can,
  onOpen,
}: {
  unit: string;
  can: LeaveAccess;
  onOpen: (holiday: Holiday) => void;
}) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery(leavesQuery(unit));
  const { items: leaves, holidays } = query.data ?? { items: [], holidays: [] };
  const groups = groupLeaves(leaves);
  const quiet = groups.length === 0 && holidays.length === 0;
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    ask(undefined);
  };
  const add = (can.ask || can.holiday) && <LeaveActions {...{ can }} onAsk={ask} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_boarding_leave()} actions={!quiet && add} />
      {query.data && holidays.length > 0 && (
        <Block>
          <HolidaysCard leaves={query.data} onOpen={onOpen} />
        </Block>
      )}
      {groups.map(({ group, items }) => (
        <Block key={group}>
          <Card aria-label={heads[group].title()}>
            <CardHeader icon={heads[group].icon} title={heads[group].title()} />
            <DataList
              columns={columns}
              rows={items.map((leave) => ({
                key: leave.id,
                onClick: () => ask(leave),
                cells: [
                  <Pupil key="pupil" leave={leave} />,
                  leaveKinds[leave.kind](),
                  leaveSpan(leave),
                  <Standing key="state" leave={leave} />,
                ],
              }))}
            />
          </Card>
        </Block>
      ))}
      {quiet && (
        <Block>
          <Card>
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                query.data && (
                  <EmptyState
                    title={m.lvo_none()}
                    description={m.lvo_none_hint()}
                    action={add || undefined}
                  />
                )
              }
            >
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {asked && query.data && (
        <LeaveSheets
          {...{ unit, can, asked }}
          today={query.data.today}
          onSaved={settle}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

function LeaveActions({ can, onAsk }: { can: LeaveAccess; onAsk: (asked: Asked) => void }) {
  return (
    <>
      {can.holiday && (
        <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("holiday")}>
          <HouseLineIcon aria-hidden />
          {m.hol_new()}
        </Button>
      )}
      {can.ask && (
        <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => onAsk("new")}>
          <PlusIcon aria-hidden />
          {m.lvo_new()}
        </Button>
      )}
    </>
  );
}

function LeaveSheets({
  unit,
  can,
  asked,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  can: LeaveAccess;
  asked: Asked;
  today: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <>
      {asked === "new" && (
        <NewLeaveSheet unit={unit} today={today} onSaved={onSaved} onClose={onClose} />
      )}
      {asked === "holiday" && (
        <HolidayDialog
          unit={unit}
          today={today}
          onSaved={() => onSaved(m.hol_saved())}
          onClose={onClose}
        />
      )}
      {typeof asked === "object" && (
        <LeaveSheet
          unit={unit}
          leave={asked}
          today={today}
          can={can}
          onSaved={onSaved}
          onClose={onClose}
        />
      )}
    </>
  );
}

const Pupil = ({ leave }: { leave: ResidentLeave }) => (
  <span className="flex min-w-0 flex-col gap-0.5">
    <span>{leave.studentName}</span>
    <span className="text-sm font-normal text-muted-foreground @xl:hidden">{leaveSpan(leave)}</span>
  </span>
);

function Standing({ leave }: { leave: ResidentLeave }) {
  const { name, tone } = standingOf(leave);
  return <Badge tone={tone}>{name}</Badge>;
}
