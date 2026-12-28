import {
  listTimelineClasses,
  listTimelinePupils,
  getStudentTimeline,
  getAttendanceRules,
  previewAttendanceRule,
  updateAttendanceRule,
  listFollowUps,
  finishFollowUp,
  type TimelineChoices,
  type StudentTimeline,
  type AttendanceRules,
  type AttendanceRule,
  type RulePreview,
  type RuleSetting,
  type FollowUps,
  type FollowUpResult,
} from "@cendekia/api-client/search";

import { ok, json } from "~/api/desk-requests";

const staff = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
export const searchApi = {
  classes: (unit: string) => ok<TimelineChoices>(listTimelineClasses(staff(unit))),
  pupils: (unit: string, classId: string) =>
    ok<TimelineChoices>(listTimelinePupils(classId, staff(unit))),
  records: (unit: string, studentId: string) =>
    ok<StudentTimeline>(getStudentTimeline(studentId, staff(unit))),
  rules: (unit: string) => ok<AttendanceRules>(getAttendanceRules(staff(unit))),
  preview: (unit: string, kind: AttendanceRule["kind"], days: number) =>
    ok<RulePreview>(previewAttendanceRule(kind, { days }, staff(unit))),
  save: (unit: string, kind: AttendanceRule["kind"], body: RuleSetting) =>
    ok<AttendanceRule>(updateAttendanceRule(kind, body, staff(unit))),
  tasks: (unit: string) => ok<FollowUps>(listFollowUps(staff(unit))),
  finish: (unit: string, id: string) => ok<FollowUpResult>(finishFollowUp(id, staff(unit))),
};
