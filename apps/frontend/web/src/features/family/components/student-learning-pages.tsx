import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Facts, Tags } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@heroicons/react/20/solid";
import {
  CalendarIcon,
  ChartBarIcon,
  ClipboardDocumentCheckIcon,
  RectangleStackIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";

import { MeterList } from "~/components/dashboard/meter-list";
import { StatusWord } from "~/components/display/status-word";

import { useFamilyState, taskStatus } from "../hooks/demo-family";
import { FamilyLiveGate } from "./family-live-gate";
import { FAMILY_GRADES } from "./family-school-pages";
import { SubmitSheet } from "./submit-sheet";

const TASKS_ICON = <ClipboardDocumentCheckIcon />;
const EXAM_ICON = <RectangleStackIcon />;
const CALENDAR_ICON = <CalendarIcon />;
const CHART_ICON = <ChartBarIcon />;
const COUNTDOWN_BADGE = <Badge tone="info">{m.portal_6_days_left()}</Badge>;

export function StudentTasksPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_assignments()} />;
  }
  return <StudentTasksView />;
}

export function StudentTasksView() {
  const [tab, setTab] = useState<"Belum" | "Selesai">("Belum");
  const { tasks, repo } = useFamilyState();
  const [doing, setDoing] = useState<string | null>(null);

  const pendingCount = tasks.filter((task) => task.status === "Belum").length;
  const rows = tasks.filter((task) =>
    tab === "Belum" ? task.status === "Belum" : task.status !== "Belum",
  );

  const tabSwitch = useMemo(
    () => (
      <Segmented
        size="xs"
        value={tab}
        onChange={setTab}
        options={[
          { value: "Belum", label: m.portal_pending_task(), count: pendingCount },
          { value: "Selesai", label: m.portal_done_task() },
        ]}
      />
    ),
    [tab, pendingCount],
  );

  return (
    <Page>
      <PageHeader title={m.nav_assignments()} />
      <Block>
        <Card>
          <CardHeader icon={TASKS_ICON} title={m.portal_my_assignments()} actions={tabSwitch} />
          <ul className="flex flex-col gap-2 p-3">
            {rows.map((task) => (
              <li key={task.title} className="flex items-center gap-3 rounded-lg bg-subtle p-3">
                <span className="min-w-0 flex-1">
                  <span className="block text-sm font-medium">{task.title}</span>
                  <Tags items={[task.subject, task.due]} />
                </span>
                {task.status === "Belum" ? (
                  <Button size="xs" variant="primary" onClick={() => setDoing(task.title)}>
                    {m.family_work_on()}
                  </Button>
                ) : (
                  <StatusWord>{taskStatus(task.status)}</StatusWord>
                )}
              </li>
            ))}
          </ul>
          {rows.length === 0 && tab === "Belum" && (
            <CardBody>
              <p>{m.portal_all_done()}</p>
              <Button variant="secondary" onClick={() => setTab("Selesai")}>
                {m.portal_show_done()}
              </Button>
            </CardBody>
          )}
          <SubmitSheet
            key={doing}
            open={Boolean(doing)}
            onOpenChange={(open) => {
              if (!open) setDoing(null);
            }}
            title={doing ?? ""}
            onSave={() => {
              if (doing) repo.submit(doing);
            }}
          />
        </Card>
      </Block>
    </Page>
  );
}

const EXAMS = [
  {
    day: 16,
    wd: m.portal_mon(),
    subject: "Matematika",
    time: "07.30–08.30",
    room: m.portal_computer_lab_seat_12(),
    count: 40,
    state: m.portal_next(),
  },
  {
    day: 17,
    wd: m.portal_tue(),
    subject: "Bahasa Indonesia",
    time: "07.30–08.30",
    room: m.portal_computer_lab_seat_12(),
    count: 35,
    state: m.portal_scheduled(),
  },
  {
    day: 18,
    wd: m.portal_wed(),
    subject: "IPAS",
    time: "07.30–08.30",
    room: m.portal_room_4b_paper_exam(),
    count: 30,
    state: m.portal_scheduled(),
  },
  {
    day: 19,
    wd: m.portal_thu(),
    subject: "PAI dan Bahasa Arab",
    time: "07.30–09.00",
    room: m.portal_computer_lab_seat_12(),
    count: 50,
    state: m.portal_scheduled(),
  },
] as const;

const PAST_RESULTS = [
  { subject: "Bahasa Inggris", kind: "Kuis 3", score: 88 },
  { subject: "Matematika", kind: "Ulangan harian 4", score: 74 },
  { subject: "IPAS", kind: "Kuis 2", score: 91 },
  { subject: "Bahasa Indonesia", kind: "Menulis cerita", score: 85 },
  { subject: "PAI", kind: "Hafalan", score: 95 },
] as const;

export function StudentExamsPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_exams()} />;
  }
  return <StudentExamsView />;
}

export function StudentExamsView() {
  const next = EXAMS[0];
  const { practiced, repo } = useFamilyState();
  const [doing, setDoing] = useState(false);

  return (
    <Page>
      <PageHeader title={m.nav_exams()} meta={[m.portal_midterms_nov_16_19()]} />
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader
            icon={EXAM_ICON}
            title={m.portal_exam({ subject: next.subject })}
            description={m.portal_first_semester_midterm_assessment()}
            actions={COUNTDOWN_BADGE}
          />
          <CardBody>
            <div className="flex flex-col gap-5">
              <div className="flex items-end gap-6">
                <div>
                  <div className="text-xs text-muted-foreground">{m.portal_starts()}</div>
                  <div className="text-4xl leading-none font-semibold tracking-tight tabular">
                    07.30
                  </div>
                </div>
                <div className="pb-0.5 text-sm text-muted-foreground">
                  {m.portal_monday_november_16_2026()}
                  <br />
                  {next.room}
                </div>
              </div>
              <dl className="grid grid-cols-3 gap-px overflow-hidden rounded-xl bg-border text-sm">
                {[
                  [m.portal_questions(), m.portal_question_count({ count: next.count })],
                  [m.portal_duration(), m.portal_60_minutes()],
                  [m.portal_token(), m.portal_from_the_proctor()],
                ].map(([label, value]) => (
                  <div key={label} className="bg-subtle px-3.5 py-2.5">
                    <dt className="text-xs text-muted-foreground">{label}</dt>
                    <dd className="mt-0.5 font-medium">{value}</dd>
                  </div>
                ))}
              </dl>
            </div>
          </CardBody>
          <CardFooter actions>
            <span className="text-xs text-muted-foreground">{m.portal_exam_open()}</span>
          </CardFooter>
        </Card>

        <ExamReadinessCard practiced={practiced} onPractice={() => setDoing(true)} />
      </Block>

      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader
            icon={CALENDAR_ICON}
            title={m.portal_midterm_schedule()}
            description={m.portal_november_16_19_4_subjects()}
          />
          <ul className="flex flex-col gap-2 px-5 pt-2 pb-5">
            {EXAMS.map((exam, index) => (
              <li
                key={exam.day}
                className={cn(
                  "flex items-center gap-4 rounded-xl p-2.5 pr-4 ring-hairline",
                  index === 0 && "bg-primary-soft",
                )}
              >
                <span
                  className={cn(
                    "flex w-12 shrink-0 flex-col items-center rounded-lg bg-card py-1.5 shadow-raised",
                    index === 0 && "text-primary-ink ring-2 ring-primary",
                  )}
                >
                  <span
                    className={cn("text-xs", index === 0 ? "font-medium" : "text-muted-foreground")}
                  >
                    {exam.wd}
                  </span>
                  <span className="text-lg leading-tight font-semibold tabular">{exam.day}</span>
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-semibold">{exam.subject}</span>
                  <Tags items={[exam.time, exam.room]} />
                </span>
                <span className="hidden text-xs text-muted-foreground tabular @lg:inline">
                  {m.portal_question_count({ count: exam.count })}
                </span>
                <Badge tone={index === 0 ? "info" : "neutral"}>{exam.state}</Badge>
              </li>
            ))}
          </ul>
        </Card>

        <Card className="@5xl:col-span-5">
          <CardHeader
            icon={CHART_ICON}
            title={m.portal_latest_results()}
            description={m.portal_target_score_75()}
          />
          <CardBody>
            <MeterList
              rows={PAST_RESULTS.map((result) => ({
                label: `${result.subject} — ${result.kind}`,
                value: result.score,
                reading: String(result.score),
                tone: result.score < 75 ? "warning" : "primary",
              }))}
            />
          </CardBody>
        </Card>
      </Block>

      <SubmitSheet
        open={doing}
        onOpenChange={setDoing}
        title={m.portal_practice_set_3()}
        onSave={() => repo.save({ practiced: true })}
      />
    </Page>
  );
}

function ExamReadinessCard({
  practiced,
  onPractice,
}: {
  practiced: boolean;
  onPractice: () => void;
}) {
  const checks = [
    { title: m.portal_exam_admission_card(), sub: m.portal_number_4b_012(), ok: true },
    {
      title: m.portal_lab_equipment_tested(),
      sub: m.portal_computer_12_passed_on_friday(),
      ok: true,
    },
    { title: m.portal_exam_camera(), sub: m.portal_guardian_approved_no_recording(), ok: true },
    {
      title: m.portal_practice_questions(),
      sub: practiced ? m.portal_3_of_3_practice_sets() : m.portal_2_of_3_practice_sets(),
      ok: practiced,
    },
  ];

  return (
    <Card className="@5xl:col-span-5">
      <CardHeader
        icon={TASKS_ICON}
        title={m.portal_exam_readiness()}
        description={practiced ? m.portal_4_of_4_ready() : m.portal_3_of_4_ready()}
      />
      <CardBody>
        <Progress value={practiced ? 100 : 75} className="mb-4" />
        <ul className="flex flex-col gap-1">
          {checks.map((item) => (
            <li key={item.title} className="flex items-center gap-3 rounded-lg px-1 py-2">
              <span
                aria-hidden
                className={cn(
                  "grid size-6 shrink-0 place-items-center rounded-full",
                  item.ok
                    ? "bg-primary text-primary-foreground"
                    : "ring-1 ring-border-strong ring-inset",
                )}
              >
                {item.ok && <CheckIcon className="size-3.5" />}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-medium">
                  {item.title}
                  <span className="sr-only">
                    {item.ok ? m.portal_ready() : m.portal_pending_belum()}
                  </span>
                </span>
                <span className="block truncate text-xs text-muted-foreground">
                  <Facts>{item.sub}</Facts>
                </span>
              </span>
              {!item.ok && (
                <Button size="sm" variant="secondary" onClick={onPractice}>
                  {m.family_work_on()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  );
}

const RECENT_GRADES = [
  { title: "Kuis pecahan", subject: "MTK", score: 72 },
  { title: "Poster siklus air", subject: "IPAS", score: 88 },
  { title: "Membaca nyaring", subject: "B. Indo", score: 85 },
] as const;

export function StudentGradesPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_grades()} />;
  }
  return <StudentGradesView />;
}

export function StudentGradesView() {
  return (
    <Page>
      <PageHeader title={m.nav_grades()} meta={[m.portal_first_semester()]} />
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader
            icon={CHART_ICON}
            title={m.portal_my_grades()}
            description={m.portal_target_score_70()}
          />
          <CardBody>
            <MeterList
              rows={FAMILY_GRADES.map((grade) => ({
                label: grade.label,
                value: grade.value,
                reading: String(grade.value),
                tone: grade.value < 80 ? "warning" : "primary",
              }))}
            />
          </CardBody>
        </Card>
        <Card className="@5xl:col-span-5">
          <CardHeader title={m.portal_recent_assessments()} />
          <ul className="flex flex-col divide-y divide-border px-5 pb-2">
            {RECENT_GRADES.map((item) => (
              <li key={item.title} className="flex items-center gap-3 py-2.5">
                <span className="min-w-0 flex-1 text-sm">
                  {item.title}
                  <span className="block text-xs text-muted-foreground">
                    <Facts>{item.subject}</Facts>
                  </span>
                </span>
                <Badge tone={item.score >= 80 ? "success" : "neutral"}>{item.score}</Badge>
              </li>
            ))}
          </ul>
        </Card>
      </Block>
    </Page>
  );
}
