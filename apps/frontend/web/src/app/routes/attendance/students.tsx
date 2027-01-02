import { createFileRoute } from "@tanstack/react-router";

import { AttendancePage } from "~/features/attendance";
import { PhoneClassScope, useCanDecide, useReadPermission, useScopeUnit } from "~/features/shell";

const route = "/attendance/students";

// A principal oversees this page in Pantau and still enters a late day or a correction, so the lens does not decide.
function AttendanceRoute() {
  const can = {
    register: useReadPermission("attendance.register.read"),
    submit: useCanDecide(route, "attendance.register.create"),
    correct: useCanDecide(route, "attendance.correction.create"),
    month: useReadPermission("attendance.monthly_report.read"),
    policies: useReadPermission("setting.policy.propose"),
    semester: useReadPermission("attendance.semester_recap.read"),
    review: useReadPermission("attendance.correction_request.read"),
    request: useCanDecide(route, "attendance.correction_request.create"),
    decide: useCanDecide(route, "attendance.correction_request.decide"),
  };
  return <AttendancePage unit={useScopeUnit()} can={can} phoneScope={<PhoneClassScope inline />} />;
}
export const Route = createFileRoute("/attendance/students")({ component: AttendanceRoute });
