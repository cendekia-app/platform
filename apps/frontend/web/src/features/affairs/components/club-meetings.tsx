import type { ClubMeeting, ClubMeetingLine } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CalendarCheckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";

import { affairsApi, keys } from "../hooks/affairs-api";

export const dayOf = (day: string) => formatDate(new Date(day));

export const Meetings = ({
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

export function MeetingReader({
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
