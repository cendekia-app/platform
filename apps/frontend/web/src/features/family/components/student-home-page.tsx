import { m } from "@cendekia/i18n/messages";

import { Bento } from "~/components/page/bento";
import { Block, Page, PageHeader } from "~/components/page/page";

import { demoFamilyData } from "../hooks/demo-family";
import {
  AttendanceCard,
  buildFamilyStats,
  CanteenCard,
  ExamsCard,
  GradesCard,
  RecentCard,
  SavingsCard,
  ScheduleCard,
  TasksCard,
} from "./family-home-cards";
import { FamilyLiveGate } from "./family-live-gate";

export function StudentHomePage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_my_school()} />;
  }
  return <StudentHomeView unitName={unitName} />;
}

function StudentHomeView({ unitName }: { unitName?: string | null }) {
  const { child } = demoFamilyData(unitName);
  const firstName = child.name.split(" ")[0] ?? child.name;
  const stats = buildFamilyStats("student", child);

  return (
    <Page>
      <PageHeader
        title={m.family_student_greeting({ name: firstName })}
        meta={[m.family_semester()]}
      />

      <Block className="grid grid-cols-2 gap-3 @5xl:grid-cols-4">{stats}</Block>

      <Bento
        items={[
          { key: "tasks", size: "wide", render: (c) => <TasksCard key="tasks" className={c} /> },
          {
            key: "schedule",
            size: "narrow",
            render: (c) => <ScheduleCard key="schedule" className={c} />,
          },
          {
            key: "grades",
            size: "narrow",
            render: (c) => <GradesCard key="grades" className={c} />,
          },
          {
            key: "attendance",
            size: "narrow",
            render: (c) => <AttendanceCard key="attendance" className={c} />,
          },
          {
            key: "exams",
            size: "narrow",
            render: (c) => <ExamsCard key="exams" className={c} />,
          },
          {
            key: "savings",
            size: "wide",
            render: (c) => <SavingsCard key="savings" child={child} className={c} />,
          },
          {
            key: "recent",
            size: "narrow",
            render: (c) => <RecentCard key="recent" who="student" className={c} />,
          },
          {
            key: "canteen",
            size: "narrow",
            render: (c) => <CanteenCard key="canteen" who="student" child={child} className={c} />,
          },
        ]}
      />
    </Page>
  );
}
