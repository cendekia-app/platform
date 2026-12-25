import type { CourseAgendaItem } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CalendarBlankIcon, CalendarCheckIcon, CheckSquareIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { meetingTime } from "~/lib/course";
import { shortDay } from "~/lib/day-text";

import { courseApi, keys } from "../hooks/course-api";
import { agendaOf, sessionStanding } from "../model/standing";
import { type SessionAccess, SessionSheet } from "./session-sheet";

/** What a tutor teaches today and next, and where attendance is missing (0065 FR-008). */
export function SessionsPage({ unit, can }: { unit: string | null; can: SessionAccess }) {
  return unit ? (
    <Agenda key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.nav_course_sessions()} />
  );
}

function Agenda({ unit, can }: { unit: string; can: SessionAccess }) {
  const client = useQueryClient();
  const [opened, open] = useState<string>();
  const query = useQuery({ queryKey: keys.agenda(unit), queryFn: () => courseApi.agenda(unit) });
  const agenda = query.data && agendaOf(query.data.items, query.data.today);
  const parts = agenda
    ? [
        { title: m.crs_needs_attendance(), icon: <CheckSquareIcon />, items: agenda.due },
        { title: m.crs_today(), icon: <CalendarCheckIcon />, items: agenda.today },
        { title: m.crs_coming(), icon: <CalendarBlankIcon />, items: agenda.coming },
      ].filter(({ items }) => items.length > 0)
    : [];
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_course_sessions()} />
      {parts.length > 0 ? (
        parts.map((part) => (
          <Block key={part.title}>
            <Part {...part} onOpen={open} />
          </Block>
        ))
      ) : (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => (
                <EmptyState
                  icon={<CalendarBlankIcon />}
                  title={m.crs_agenda_none()}
                  description={can.manage ? m.crs_agenda_none_hint() : m.crs_agenda_none_read()}
                />
              )}
            </ListState>
          </Card>
        </Block>
      )}
      {opened && (
        <SessionSheet
          unit={unit}
          id={opened}
          can={can}
          onSaved={(text) => {
            void client.invalidateQueries({ queryKey: keys.all(unit) });
            toast.success(text);
            open(undefined);
          }}
          onClose={() => open(undefined)}
        />
      )}
    </Page>
  );
}

const columns: DataColumn[] = [
  { label: m.crs_session(), main: true },
  { label: m.crs_cohort(), width: "w-48", hide: "@xl" },
  { label: m.crs_tutor(), width: "w-44", hide: "@3xl" },
  { label: m.crs_learners(), width: "w-20", align: "right", hide: "@2xl" },
  { label: m.lvo_status(), width: "w-36", align: "right", strong: true },
];

function Part({
  title,
  icon,
  items,
  onOpen,
}: {
  title: string;
  icon: ReactNode;
  items: readonly CourseAgendaItem[];
  onOpen: (id: string) => void;
}) {
  return (
    <Card aria-label={title}>
      <CardHeader icon={icon} title={title} />
      <DataList
        columns={columns}
        rows={items.map((session) => {
          const { name, tone } = sessionStanding(session);
          return {
            key: session.id,
            onClick: () => onOpen(session.id),
            cells: [
              <span key="day" className="flex min-w-0 flex-col gap-0.5">
                {shortDay(session.day)}
                <span className="font-normal text-muted-foreground">{meetingTime(session)}</span>
                <span className="font-normal text-muted-foreground @xl:hidden">
                  {session.cohortName}
                </span>
              </span>,
              session.cohortName,
              session.tutorName,
              formatNumber(session.learners),
              <Badge key="standing" tone={tone}>
                {name()}
              </Badge>,
            ],
          };
        })}
      />
    </Card>
  );
}
