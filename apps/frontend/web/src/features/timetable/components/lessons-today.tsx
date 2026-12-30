import type { JournalLesson } from "@cendekia/api-client/academic";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button, buttonVariants } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ChalkboardTeacherIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

import { RouteLink } from "~/components/dashboard/route-link";
import { useJournalWeek } from "~/hooks/use-journal-week";
import { mondayOf } from "~/lib/week";

import { ownWeek } from "../model/journal";
import { JournalSheet, lessonHours, subjectOf } from "./journal-sheet";

const icon = <ChalkboardTeacherIcon />;

/** The reader's own lessons of today, each with its journal one tap away. Left out for who does not teach. */
export function LessonsToday({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [writing, write] = useState<JournalLesson>();
  const { query } = useJournalWeek(unit, mondayOf(today));
  const own = query.data && ownWeek(query.data);
  if (!own) return null;
  const close = () => {
    write(undefined);
    void query.refetch();
  };
  return (
    <Card>
      <CardHeader
        icon={icon}
        title={m.dashboard_lessons_today()}
        description={own.left ? m.jrn_left({ count: formatNumber(own.left) }) : m.jrn_all_done()}
        actions={
          <RouteLink
            route="/curriculum/journal"
            className={buttonVariants({ variant: "ghost", size: "xs" })}
          >
            {m.nav_teaching_journal()}
          </RouteLink>
        }
      />
      {own.lessons.length === 0 ? (
        <p className="px-5 pt-2 pb-5 text-sm text-muted-foreground">
          {m.dashboard_no_lessons_today()}
        </p>
      ) : (
        <ul className="flex flex-col divide-y px-5 pb-2 text-sm">
          {own.lessons.map((lesson) => (
            <li
              key={`${lesson.teachingId}-${lesson.groupId}-${lesson.firstHour}`}
              className="flex min-h-14 items-center gap-3 py-2"
            >
              <div className="min-w-0 flex-1">
                <p className="font-medium">
                  {lesson.classGroupName} · {subjectOf(lesson)}
                </p>
                <p className="text-muted-foreground tabular">{lessonHours(lesson)}</p>
                {lesson.task && (
                  <p className="wrap-anywhere whitespace-pre-line text-muted-foreground">
                    {m.cv_assignment({ task: lesson.task })}
                  </p>
                )}
              </div>
              {lesson.entry ? (
                <span className="text-success-ink">{m.jrn_written()}</span>
              ) : (
                canWrite && (
                  <Button
                    size="sm"
                    variant="secondary"
                    aria-label={m.jrn_write_of({
                      name: `${lesson.classGroupName}, ${subjectOf(lesson)}, ${lessonHours(lesson)}`,
                    })}
                    onClick={() => write(lesson)}
                  >
                    {m.jrn_write()}
                  </Button>
                )
              )}
            </li>
          ))}
        </ul>
      )}
      {writing && (
        <JournalSheet
          unit={unit}
          lesson={writing}
          onSaved={() => {
            toast.success(m.jrn_saved({ name: writing.classGroupName }));
            close();
          }}
          onClose={close}
        />
      )}
    </Card>
  );
}
