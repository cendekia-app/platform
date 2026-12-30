import type { MyChild } from "@cendekia/api-client/access";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Tags } from "@cendekia/ui/components/tag";
import type { ComponentType } from "react";

import { ChildAnnouncements } from "./child-announcements";
import { ChildAttendance } from "./child-attendance";
import { ChildBoarding } from "./child-boarding";
import { ChildCoop } from "./child-coop";
import { ChildCourses } from "./child-courses";
import { ChildDiary } from "./child-diary";
import { ChildExams } from "./child-exams";
import { ChildHealth } from "./child-health";
import { ChildIndex, Destination } from "./child-index";
import { ChildLearningPlans } from "./child-learning-plans";
import { ChildLeave } from "./child-leave";
import { ChildMemorisation } from "./child-memorisation";
import { ChildMessages } from "./child-messages";
import { ChildOnward } from "./child-onward";
import { ChildPickup } from "./child-pickup";
import { ChildPocketMoney } from "./child-pocket-money";
import { ChildReportCards } from "./child-report-cards";
import { ChildRides } from "./child-rides";
import { ChildRubrics } from "./child-rubrics";
import { ChildSavings } from "./child-savings";
import { ChildTasks } from "./child-tasks";
import { ChildTimetable } from "./child-timetable";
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
    <div
      data-guardian-page={child.self ? undefined : ""}
      className={
        child.self
          ? "flex flex-col gap-4"
          : "group/child flex flex-col gap-4 md:grid md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] md:items-start md:gap-6"
      }
    >
      <div
        className={
          child.self ? undefined : "contents md:sticky md:top-20 md:flex md:flex-col md:gap-5"
        }
      >
        <div
          className={
            child.self
              ? "flex items-center gap-3"
              : "sticky top-14 z-10 -my-2 flex items-center gap-3 bg-canvas py-2 md:static md:my-0 md:py-0"
          }
        >
          <Avatar name={child.fullName} size="lg" aria-hidden />
          <div className="min-w-0">
            <h1 className="text-xl font-semibold wrap-anywhere">{child.fullName}</h1>
            <Tags items={[child.className, child.unitName]} />
          </div>
        </div>
        {!child.self && <ChildIndex name={child.fullName} bills={!!Bills} />}
      </div>
      <div className="flex min-w-0 flex-col gap-4">
        {!child.self && <GuardianBook child={child} bills={Bills} />}
        {child.self && <ChildExams child={child.id} />}
        <ChildTimetable child={child.id} />
        <ChildTasks child={child.id} self={child.self} />
        {child.self && <ChildAttendance child={child.id} />}
        {!child.self && (
          <>
            <ChildPickup child={child.id} />
            <ChildRides child={child.id} />
            <ChildDiary child={child.id} />
            <ChildOnward child={child.id} name={child.fullName} />
            <ChildLeave child={child.id} />
          </>
        )}
        <ChildBoarding child={child.id} self={child.self} />
        {!child.self && <ChildHealth child={child.id} />}
        {!child.self && <ChildLearningPlans child={child.id} />}
        <ChildCourses child={child.id} />
        <ChildVocational child={child.id} />
        <ChildMemorisation child={child.id} />
        {child.self && <ChildReportCards child={child.id} />}
        {child.self && <ChildRubrics child={child.id} />}
        <ChildAnnouncements child={child.id} recordOpening={!child.self} />
      </div>
    </div>
  );
}

function GuardianBook({
  child,
  bills: Bills,
}: {
  child: MyChild;
  bills?: ComponentType<{ child: string }>;
}) {
  return (
    <>
      <Destination id="child-attendance">
        <ChildAttendance child={child.id} name={child.fullName} />
      </Destination>
      <Destination id="child-messages">
        <ChildMessages child={child.id} />
      </Destination>
      <Destination id="child-reports">
        <div className="flex flex-col gap-4">
          <ChildReportCards child={child.id} />
          <ChildRubrics child={child.id} />
        </div>
      </Destination>
      <Destination id="child-savings">
        <ChildSavings child={child.id} />
      </Destination>
      {Bills && (
        <Destination id="child-bills">
          <Bills child={child.id} />
        </Destination>
      )}
      <ChildPocketMoney child={child.id} />
      <ChildCoop child={child.id} />
    </>
  );
}
