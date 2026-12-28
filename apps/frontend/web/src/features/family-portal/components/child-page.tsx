import type { MyChild } from "@cendekia/api-client/access";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Tags } from "@cendekia/ui/components/tag";
import type { ComponentType } from "react";

import { AbsenceAlert } from "./absence-alert";
import { ChildAnnouncements } from "./child-announcements";
import { ChildAttendance } from "./child-attendance";
import { ChildBoarding } from "./child-boarding";
import { ChildCoop } from "./child-coop";
import { ChildCourses } from "./child-courses";
import { ChildDiary } from "./child-diary";
import { ChildExams } from "./child-exams";
import { ChildHealth } from "./child-health";
import { ChildLearningPlans } from "./child-learning-plans";
import { ChildLeave } from "./child-leave";
import { ChildMemorisation } from "./child-memorisation";
import { ChildMessages } from "./child-messages";
import { ChildOnward } from "./child-onward";
import { ChildPickup } from "./child-pickup";
import { ChildPocketMoney } from "./child-pocket-money";
import { ChildReportCards } from "./child-report-cards";
import { ChildRides } from "./child-rides";
import { ChildSavings } from "./child-savings";
import { ChildTasks } from "./child-tasks";
import { ChildVocational } from "./child-vocational";

/**
 * What the school shows a guardian about one child, or a student about themself. Every part asks for itself, so one that
 * fails leaves the rest. Money, messages, leave, health, learning plans, pickup and the next school stay with the
 * guardian (0038 FR-007).
 */
export function ChildPage({
  child,
  bills: Bills,
}: {
  child: MyChild;
  bills?: ComponentType<{ child: string }>;
}) {
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center gap-3">
        <Avatar name={child.fullName} size="lg" aria-hidden />
        <div className="min-w-0">
          <h1 className="text-xl font-semibold wrap-anywhere">{child.fullName}</h1>
          <Tags items={[child.className, child.unitName]} />
        </div>
      </div>
      {!child.self && (
        <>
          <AbsenceAlert child={child.id} name={child.fullName} />
          {Bills && <Bills child={child.id} />}
          <ChildSavings child={child.id} />
          <ChildPocketMoney child={child.id} />
          <ChildCoop child={child.id} />
        </>
      )}
      {child.self && <ChildExams child={child.id} />}
      <ChildTasks child={child.id} self={child.self} />
      <ChildAttendance child={child.id} />
      {!child.self && (
        <>
          <ChildPickup child={child.id} />
          <ChildRides child={child.id} />
          <ChildDiary child={child.id} />
          <ChildOnward child={child.id} name={child.fullName} />
          <ChildLeave child={child.id} />
          <ChildMessages child={child.id} />
        </>
      )}
      <ChildBoarding child={child.id} self={child.self} />
      {!child.self && <ChildHealth child={child.id} />}
      {!child.self && <ChildLearningPlans child={child.id} />}
      <ChildCourses child={child.id} />
      <ChildVocational child={child.id} />
      <ChildMemorisation child={child.id} />
      <ChildReportCards child={child.id} />
      <ChildAnnouncements child={child.id} recordOpening={!child.self} />
    </div>
  );
}
