import type { ResidentLeave } from "@cendekia/api-client/boarding";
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
  PlusIcon,
  SealCheckIcon,
  SignOutIcon,
  WarningCircleIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { leaveKinds, leaveSpan, standingOf } from "~/lib/boarding-leave";

import { boardingApi, keys } from "../hooks/boarding-api";
import { groupLeaves, type LeaveGroup } from "../model/leaves";
import { LeaveSheet } from "./leave-sheet";
import { NewLeaveSheet } from "./new-leave-sheet";

export type LeaveAccess = { ask: boolean; decide: boolean; pass: boolean; cancel: boolean };

/** Who is late, who is outside and what waits for a decision (0063 UX-001). */
export function LeavesPage({ unit, can }: { unit: string | null; can: LeaveAccess }) {
  return unit ? (
    <Leaves key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.nav_boarding_leave()} />
  );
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

function Leaves({ unit, can }: { unit: string; can: LeaveAccess }) {
  const client = useQueryClient();
  const [asked, ask] = useState<"new" | ResidentLeave>();
  const query = useQuery({
    queryKey: keys.leaves(unit),
    queryFn: () => boardingApi.leaves(unit),
  });
  const groups = groupLeaves(query.data?.items ?? []);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    ask(undefined);
  };
  const add = can.ask && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.lvo_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_boarding_leave()} actions={groups.length > 0 && add} />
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
      {groups.length === 0 && (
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
      {asked === "new" && query.data && (
        <NewLeaveSheet
          unit={unit}
          today={query.data.today}
          onSaved={settle}
          onClose={() => ask(undefined)}
        />
      )}
      {typeof asked === "object" && query.data && (
        <LeaveSheet
          unit={unit}
          leave={asked}
          today={query.data.today}
          can={can}
          onSaved={settle}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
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
