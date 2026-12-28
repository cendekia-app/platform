import type { LessonPlan } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { CaretLeftIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { WeekSwitch } from "~/components/page/week-switch";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useJournalWeek } from "~/hooks/use-journal-week";
import { useLessons, type Lessons } from "~/hooks/use-lessons";
import { addDays, mondayOf, validDay } from "~/lib/week";

import { keys, learningApi } from "../hooks/learning-api";
import { meetingsOf, perTeacher, type Meeting } from "../model/week";
import { ChoosePlan } from "./choose-plan";
import { PlanList } from "./plan-list";
import { PlanPage } from "./plan-page";
import { PlanSheet } from "./plan-sheet";
import { TeacherList, WeekView } from "./week-view";

const views = ["minggu", "semua"] as const;
const parameters = {
  rencana: parseAsString,
  tampilan: parseAsStringLiteral(views).withDefault("minggu"),
  minggu: parseAsString,
  guru: parseAsString,
};

type Props = { unit: string | null; canWrite: boolean; today: string };

/** What teachers mean to do (spec 0041): the week with its plans, and every plan to search. */
export function PlansPage({ unit, ...props }: Props) {
  return unit ? <Plans key={unit} unit={unit} {...props} /> : <PickUnit title={m.nav_plans()} />;
}

function Plans({ unit, canWrite, today }: Props & { unit: string }) {
  const client = useQueryClient();
  const lessons = useLessons(unit);
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const [writing, write] = useState(false);
  const writes = canWrite && lessons.mine.length > 0;
  const open = (rencana: string) => void ask({ rencana });
  if (asked.rencana)
    return (
      <PlanPage
        key={asked.rencana}
        {...{ unit, lessons, writes }}
        id={asked.rencana}
        onOpen={open}
        onBack={() => void ask({ rencana: null })}
      />
    );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_plans()}
        actions={
          writes && (
            <Button variant="primary" onClick={() => write(true)}>
              <PlusIcon aria-hidden />
              {m.lrn_plan_add()}
            </Button>
          )
        }
      />
      <Segmented
        className="self-start"
        label={m.lrn_views()}
        value={asked.tampilan}
        onChange={(tampilan) => void ask({ tampilan })}
        options={[
          { value: "minggu", label: m.lrn_view_week() },
          { value: "semua", label: m.lrn_view_all() },
        ]}
      />
      {asked.tampilan === "semua" ? (
        <Block>
          <PlanList
            unit={unit}
            subjects={lessons.subjects}
            writes={writes}
            onOpen={({ id }) => open(id)}
          />
        </Block>
      ) : (
        <Week
          {...{ unit, lessons, writes, today }}
          monday={mondayOf(validDay(asked.minggu) ? asked.minggu : today)}
          teacher={asked.guru}
          onWeek={(minggu) => void ask({ minggu })}
          onTeacher={(guru) => void ask({ guru })}
          onOpen={open}
        />
      )}
      {writing && (
        <PlanSheet
          unit={unit}
          lessons={lessons.mine}
          onSaved={(plan) => {
            void client.invalidateQueries({ queryKey: keys.plans(unit) });
            write(false);
            toast.success(m.lrn_plan_saved());
            open(plan.id);
          }}
          onClose={() => write(false)}
        />
      )}
    </Page>
  );
}

type WeekProps = {
  unit: string;
  lessons: Lessons;
  writes: boolean;
  today: string;
  monday: string;
  teacher: string | null;
  onWeek: (monday: string) => void;
  onTeacher: (staffId: string | null) => void;
  onOpen: (planId: string) => void;
};

function Week(props: WeekProps) {
  const { unit, lessons, writes, today, monday, teacher, onWeek, onTeacher, onOpen } = props;
  const client = useQueryClient();
  const [asking, ask] = useState<{ meeting: Meeting; write: boolean }>();
  const { years, query: week } = useJournalWeek(unit, monday);
  const plans = useQuery({
    queryKey: [...keys.schedule(unit), monday],
    queryFn: () => learningApi.schedule(unit, monday, addDays(monday, 6)),
  });
  const done = () => {
    void client.invalidateQueries({ queryKey: keys.schedule(unit) });
    ask(undefined);
    toast.success(m.lrn_week_saved());
  };
  const lessonOf = ({ teachingId }: Meeting) => lessons.mine.find(({ id }) => id === teachingId);
  async function planned({ id }: LessonPlan, key: string, { teachingId, day }: Meeting) {
    await learningApi.setPlan(unit, key, [{ teachingId, day }], id);
    void client.invalidateQueries({ queryKey: keys.plans(unit) });
    done();
  }
  return (
    <YearState years={years}>
      {() => (
        <Block className="flex flex-col gap-3">
          <WeekSwitch monday={monday} onGo={onWeek} />
          <ListState query={plans} explain={errorMessage}>
            {(schedule) => (
              <ListState query={week} explain={errorMessage}>
                {(journal) => {
                  const meetings = meetingsOf(journal, schedule, lessons.all);
                  const people = perTeacher(meetings);
                  const person = people.find(({ staffId }) => staffId === teacher);
                  if (journal.scope === "all" && !person)
                    return <TeacherList rows={people} onOpen={onTeacher} />;
                  return (
                    <>
                      {person && (
                        <div className="flex items-center gap-2">
                          <Button
                            size="icon"
                            variant="ghost"
                            aria-label={m.jrn_all_teachers()}
                            onClick={() => onTeacher(null)}
                          >
                            <CaretLeftIcon />
                          </Button>
                          <h2 className="text-md font-semibold">{person.name ?? m.tch_gone()}</h2>
                        </div>
                      )}
                      <WeekView
                        meetings={
                          person
                            ? meetings.filter(({ staffId }) => staffId === person.staffId)
                            : meetings
                        }
                        today={today}
                        onOpen={onOpen}
                        {...(writes && !person
                          ? { onPlan: (meeting) => ask({ meeting, write: false }) }
                          : {})}
                      />
                    </>
                  );
                }}
              </ListState>
            )}
          </ListState>
          {asking && !asking.write && (
            <ChoosePlan
              unit={unit}
              meeting={asking.meeting}
              subjects={lessons.subjects}
              onWrite={() => ask({ ...asking, write: true })}
              onDone={done}
              onClose={() => ask(undefined)}
            />
          )}
          {asking?.write && (
            <PlanSheet
              unit={unit}
              lessons={lessons.mine}
              {...(lessonOf(asking.meeting) ? { lesson: lessonOf(asking.meeting) } : {})}
              onSaved={(plan, key) => planned(plan, key, asking.meeting)}
              onClose={() => ask(undefined)}
            />
          )}
        </Block>
      )}
    </YearState>
  );
}
