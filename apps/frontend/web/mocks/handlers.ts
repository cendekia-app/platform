import { getCendekiaFinanceAPIMock } from "@cendekia/api-client/finance/msw";
import { getCendekiaOrganisationAPIMock } from "@cendekia/api-client/org/msw";
import { getCendekiaRosterAPIMock } from "@cendekia/api-client/roster/msw";

import { demoAccountingHandlers } from "./demo/accounting";
import { demoAdministrationHandlers } from "./demo/administration";
import { demoAdmissionHandlers } from "./demo/admission";
import { demoAffairsHandlers } from "./demo/affairs";
import { demoAnnouncementHandlers } from "./demo/announcements";
import { demoAttendanceHandlers } from "./demo/attendance";
import { demoAuditHandlers } from "./demo/audit";
import { demoCalendarHandlers } from "./demo/calendar";
import { demoCardHandlers } from "./demo/cards";
import { demoCentralHandlers } from "./demo/central";
import { demoRosterHandlers } from "./demo/class-groups";
import { demoCustomFieldHandlers } from "./demo/custom-fields";
import { demoEnrolments } from "./demo/enrolments";
import { demoExamHandlers } from "./demo/exams";
import { demoFeeHandlers } from "./demo/fees";
import { demoFoundationHandlers } from "./demo/foundation";
import { demoGovernanceHandlers } from "./demo/governance";
import { demoGradingHandlers } from "./demo/grading";
import { demoGuardianHandlers } from "./demo/guardians";
import { demoHrHandlers } from "./demo/hr";
import { demoLearningHandlers } from "./demo/learning";
import { demoLibraryHandlers } from "./demo/library";
import { demoPayoutHandlers } from "./demo/payouts";
import { demoPayrollHandlers } from "./demo/payroll";
import { demoPrivacyHandlers } from "./demo/privacy";
import { demoProfileHandlers } from "./demo/profile";
import { demoQualityHandlers } from "./demo/quality";
import { demoQuestionHandlers } from "./demo/questions";
import { demoRolloverHandlers } from "./demo/rollover";
import { demoStaffHandlers } from "./demo/staff";
import { demoStudentHandlers } from "./demo/students";
import { demoTimetableHandlers } from "./demo/timetable";

/** Every module's generated request handlers, answering with the examples in its openapi.yaml; demo data goes first. */
export const handlers = [
  ...demoAdmissionHandlers,
  ...demoCentralHandlers,
  ...demoFeeHandlers,
  ...demoPayoutHandlers,
  ...demoAuditHandlers,
  ...demoCalendarHandlers,
  ...demoAnnouncementHandlers,
  ...demoCardHandlers,
  ...demoAttendanceHandlers,
  ...demoPrivacyHandlers,
  ...demoGradingHandlers,
  ...demoTimetableHandlers,
  ...demoExamHandlers,
  ...demoFoundationHandlers,
  ...demoGovernanceHandlers,
  ...demoQualityHandlers,
  ...demoQuestionHandlers,
  ...demoAccountingHandlers,
  ...demoAdministrationHandlers,
  ...demoAffairsHandlers,
  ...demoLearningHandlers,
  ...demoLibraryHandlers,
  ...demoHrHandlers,
  ...demoPayrollHandlers,
  ...demoGuardianHandlers,
  ...demoCustomFieldHandlers,
  ...demoStudentHandlers,
  ...demoProfileHandlers,
  ...demoRolloverHandlers,
  ...demoRosterHandlers,
  ...demoEnrolments,
  ...demoStaffHandlers,
  ...getCendekiaFinanceAPIMock(),
  ...getCendekiaOrganisationAPIMock(),
  ...getCendekiaRosterAPIMock(),
];
