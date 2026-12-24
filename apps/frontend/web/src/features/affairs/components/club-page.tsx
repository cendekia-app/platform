import type { Club, ClubMeeting, ClubMeetingLine } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CalendarCheckIcon, PencilSimpleIcon, PlusIcon, UsersIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";

import { affairsApi, keys } from "../hooks/affairs-api";
import { clubTime, memberTable } from "../model/club";
import { ClubSheet } from "./club-sheet";
import { MeetingSheet } from "./meeting-sheet";
import { MembersSheet } from "./members-sheet";

type Props = { unit: string; id: string; canWrite: boolean; onBack: () => void };

/** One club: its members with their attendance this semester, and its meetings. */
export function ClubPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.club(unit, id),
    queryFn: () => affairsApi.club(unit, id),
  });
  if (query.data) return <OpenClub {...props} club={query.data} />;
  return (
    <LoadingPage query={query} title={m.aff_club()} back={m.aff_clubs_back()} onBack={onBack} />
  );
}

type Asking =
  | { kind: "edit" | "members" | "meet" }
  | { kind: "meeting"; day: string }
  | { kind: "change" | "discard"; meeting: ClubMeeting };

const dayOf = (day: string) => formatDate(new Date(day));

function OpenClub({ unit, club, canWrite, onBack }: Props & { club: Club }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const { members, meetings, archived } = club;
  const editable = canWrite && club.canEdit && !archived;
  const close = () => ask(undefined);
  const done = (message: string) => {
    void client.invalidateQueries({ queryKey: keys.clubs(unit) });
    void client.invalidateQueries({ queryKey: keys.club(unit, club.id) });
    close();
    toast.success(message);
  };
  const replaced = (next: Club, message: string) => {
    client.setQueryData(keys.club(unit, club.id), next);
    done(message);
  };
  /** A refused change may mean that somebody else changed the club; a closed form then starts from what is there. */
  const reopen = () => {
    void client.invalidateQueries({ queryKey: keys.club(unit, club.id) });
    close();
  };
  const setMembers = editable && (
    <Button onClick={() => ask({ kind: "members" })}>
      <UsersIcon aria-hidden />
      {m.aff_members_set()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.aff_clubs_back()} onBack={onBack}>
            {club.name}
          </BackTitle>
        }
        meta={archived ? [m.aff_club_archived()] : undefined}
        actions={
          <>
            {canWrite && club.canManage && (
              <Button onClick={() => ask({ kind: "edit" })}>
                <PencilSimpleIcon aria-hidden />
                {m.tt_edit()}
              </Button>
            )}
            {members.length > 0 && (
              <ExportMenu
                subject={m.aff_members_export({ name: club.name })}
                table={() => memberTable(club)}
              />
            )}
            {editable && members.length > 0 && (
              <Button variant="primary" onClick={() => ask({ kind: "meet" })}>
                <PlusIcon aria-hidden />
                {m.aff_meeting_add()}
              </Button>
            )}
          </>
        }
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[3fr_2fr]">
        <Card>
          <CardHeader
            title={m.aff_members()}
            icon={<UsersIcon />}
            actions={members.length > 0 && setMembers}
          />
          {members.length ? (
            <DataList
              columns={[
                { label: m.aff_pupil(), main: true },
                { label: m.aff_class(), width: "w-16", hide: "@lg" },
                { label: m.aff_present(), width: "w-14", align: "right", strong: true },
                { label: m.aff_excused(), width: "w-12", align: "right" },
                { label: m.aff_absent(), width: "w-12", align: "right" },
              ]}
              rows={members.map(({ pupil, className, present, excused, absent }) => ({
                key: pupil.id,
                cells: [
                  pupil.name || m.aff_gone(),
                  className,
                  formatNumber(present),
                  formatNumber(excused),
                  formatNumber(absent),
                ],
              }))}
            />
          ) : (
            <EmptyState
              icon={<UsersIcon />}
              title={m.aff_members_empty()}
              description={editable ? m.aff_members_empty_hint() : undefined}
              action={setMembers}
            />
          )}
        </Card>
        <div className="flex min-w-0 flex-col gap-3">
          <Card>
            <CardHeader title={m.aff_club_schedule()} />
            <div className="px-5 pb-3">
              <Facts
                items={[
                  { label: m.aff_club_schedule(), value: clubTime(club) },
                  ...(club.place ? [{ label: m.aff_club_place(), value: club.place }] : []),
                  { label: m.aff_club_coach(), value: club.coachName ?? m.tch_gone() },
                ]}
              />
            </div>
          </Card>
          <Meetings items={meetings} onOpen={(day) => ask({ kind: "meeting", day })} />
        </div>
      </Block>
      {asking?.kind === "edit" && (
        <ClubSheet
          unit={unit}
          club={club}
          onSaved={(next) => replaced(next, m.aff_club_saved())}
          onClose={reopen}
        />
      )}
      {asking?.kind === "members" && (
        <MembersSheet
          unit={unit}
          club={club}
          onSaved={(next) => replaced(next, m.aff_members_saved())}
          onClose={reopen}
        />
      )}
      {(asking?.kind === "meet" || asking?.kind === "change") && (
        <MeetingSheet
          unit={unit}
          club={club}
          meeting={asking.kind === "change" ? asking.meeting : undefined}
          onSaved={() => done(m.aff_meeting_saved())}
          onClose={close}
        />
      )}
      {asking?.kind === "meeting" && (
        <MeetingReader
          unit={unit}
          club={club.id}
          day={asking.day}
          editable={editable}
          onAsk={(kind, meeting) => ask({ kind, meeting })}
          onClose={close}
        />
      )}
      {asking?.kind === "discard" && (
        <AskDialog
          title={m.aff_meeting_discard_ask({ day: dayOf(asking.meeting.day) })}
          about={m.aff_meeting_discard_about()}
          action={m.aff_discard()}
          send={() =>
            affairsApi.saveMeeting(unit, club.id, asking.meeting.day, { activity: "", marks: [] })
          }
          onDone={() => done(m.aff_meeting_discarded())}
          onClose={close}
        />
      )}
    </Page>
  );
}

const Meetings = ({
  items,
  onOpen,
}: {
  items: readonly ClubMeetingLine[];
  onOpen: (day: string) => void;
}) => (
  <Card>
    <CardHeader title={m.aff_meetings()} icon={<CalendarCheckIcon />} />
    {items.length ? (
      <DataList
        columns={[
          { label: m.aff_date(), main: true },
          { label: m.aff_present(), width: "w-32", align: "right" },
        ]}
        rows={items.map(({ day, activity, present, total }) => ({
          key: day,
          onClick: () => onOpen(day),
          cells: [
            <span key="day" className="flex min-w-0 flex-col gap-0.5">
              {dayOf(day)}
              {activity && <span className="font-normal text-muted-foreground">{activity}</span>}
            </span>,
            m.aff_meeting_came({ present: formatNumber(present), total: formatNumber(total) }),
          ],
        }))}
      />
    ) : (
      <EmptyState icon={<CalendarCheckIcon />} title={m.aff_meetings_empty()} />
    )}
  </Card>
);

const stateName = {
  present: m.aff_present,
  excused: m.aff_excused,
  absent: m.aff_absent,
};

function MeetingReader({
  unit,
  club,
  day,
  editable,
  onAsk,
  onClose,
}: {
  unit: string;
  club: string;
  day: string;
  editable: boolean;
  onAsk: (kind: "change" | "discard", meeting: ClubMeeting) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: keys.meeting(unit, club, day),
    queryFn: () => affairsApi.meeting(unit, club, day),
    gcTime: 0,
  });
  const meeting = query.data;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.aff_meeting_of({ day: dayOf(day) })}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {({ activity, marks }) => (
              <>
                {activity && <p className="pb-3 text-sm">{activity}</p>}
                <Facts
                  className="border-t"
                  items={marks.map(({ pupil, state }) => ({
                    label: pupil.name || m.aff_gone(),
                    value: stateName[state](),
                  }))}
                />
              </>
            )}
          </ListState>
        </SheetBody>
        {editable && meeting && (
          <SheetFooter>
            <Button variant="ghost" onClick={() => onAsk("discard", meeting)}>
              {m.aff_meeting_discard()}
            </Button>
            <Button
              className="sm:ml-auto"
              variant="primary"
              onClick={() => onAsk("change", meeting)}
            >
              {m.tt_edit()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
