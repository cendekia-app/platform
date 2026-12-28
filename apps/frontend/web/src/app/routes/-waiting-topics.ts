import { m } from "@cendekia/i18n/messages";

import type { WaitingTopic } from "~/components/common/waiting-work";
import { transfersToCheck } from "~/features/accounting";
import { graduationsToIssue, lettersToIssue } from "~/features/administration";
import { toEnrol, toSelect } from "~/features/admission";
import type { ApprovalKind } from "~/features/approvals";
import { leavesToCheck, openRegisters } from "~/features/attendance";
import { newConversations } from "~/features/conversations";
import { feeTopics } from "~/features/fees";
import { answersToCheck, findingsToAnswer, policiesToRead } from "~/features/governance";
import { reportsToHandIn, reportsToPublish, returnedBooks } from "~/features/grading";
import { leavesToDecide } from "~/features/hr";
import { keysToApprove } from "~/features/integration";
import { paysToApprove } from "~/features/payroll";
import { incomingTransfers } from "~/features/people";
import { openRequests } from "~/features/privacy";
import { payoutsToDecide } from "~/features/savings-payout";
import { policiesToDecide } from "~/features/settings";
import {
  useCanAct,
  useCanDecide,
  useCanWrite,
  useIsOffered,
  useLeadsClass,
} from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";
import { openHandovers } from "~/hooks/use-live-handovers";
import { useRepositories } from "~/providers/repositories";

import { useFeeAccess } from "./billing/-fee-access";

/** The savings changes this person may approve. */
export function useApprovalKinds(): ApprovalKind[] {
  const can: Record<ApprovalKind, boolean> = {
    payment: useCanDecide("/savings/purpose-payments", "finance.purpose_payment.approve"),
    purpose: useCanDecide("/savings/purposes", "finance.purpose.approve"),
    correction: useCanDecide("/class-savings/history", "finance.correction.approve"),
  };
  return (Object.keys(can) as ApprovalKind[]).filter((kind) => can[kind]);
}

/** The queue of the approvals page, for every place but that page. */
export function useApprovalTopics(): WaitingTopic[] {
  const { approvals, settings } = useRepositories();
  const kinds = useApprovalKinds();
  const me = useShell().workspace?.accountId;
  const policies = useCanDecide("/configuration/policies", "setting.policy.approve");
  return [
    {
      key: ["cash", "approvals"],
      shown: kinds.length > 0,
      label: m.nav_approvals,
      to: "/approvals",
      load: async (unit) => ({ items: await approvals.pending(unit, kinds) }),
    },
    {
      key: ["settings", "policies"],
      shown: policies,
      label: m.nav_policies,
      to: "/configuration/policies",
      load: async (unit) => ({ items: policiesToDecide(await settings.changes(unit), me) }),
    },
  ];
}

export function useMoneyTopics(): WaitingTopic[] {
  return [
    {
      key: ["cash", "handovers"],
      shown: useCanDecide("/savings/handovers", "finance.handover.count"),
      label: m.nav_handovers,
      waiting: m.waiting_to_count,
      to: "/savings/handovers",
      load: openHandovers,
    },
    {
      key: ["cash", "payouts"],
      shown: useCanDecide("/savings/payouts", "finance.payout_batch.approve"),
      label: m.nav_payouts,
      to: "/savings/payouts",
      load: payoutsToDecide,
    },
    {
      key: ["accounting", "transfers"],
      shown: useCanWrite("/accounting/transfers", "accounting.entry.create"),
      label: m.nav_unit_transfers,
      waiting: m.waiting_transfers,
      to: "/accounting/transfers",
      load: transfersToCheck,
    },
    ...feeTopics(useFeeAccess("/billing/fees")),
  ];
}

/** What the office of the foundation and its schools wait for from each other. */
export function useGovernanceTopics(): WaitingTopic[] {
  const policies = "/foundation-org/policies";
  const audit = "/foundation-org/audit";
  const offered = useIsOffered(policies);
  const confirms = useCanWrite(policies, "consolidation.policies.confirm");
  const answers = useCanWrite(audit, "consolidation.audit.answer");
  const checks = useCanWrite(audit, "consolidation.audit.create");
  return [
    {
      key: ["governance", "policies"],
      shown: offered && confirms,
      label: m.nav_policies,
      waiting: m.waiting_policies,
      to: policies,
      load: policiesToRead,
    },
    {
      key: ["governance", "findings"],
      shown: offered && answers,
      label: m.nav_internal_audit,
      waiting: m.waiting_findings,
      to: audit,
      load: findingsToAnswer,
    },
    {
      key: ["governance", "answers"],
      shown: offered && checks,
      label: m.nav_internal_audit,
      waiting: m.waiting_answers,
      to: audit,
      load: answersToCheck,
    },
  ];
}

/** Pupils who wait for a decision about a seat. */
function useSeats(): WaitingTopic[] {
  const admission = "/admissions/waves";
  return [
    {
      key: ["admission", "selection"],
      shown: useCanDecide(admission, "admission.ranking.publish"),
      label: m.nav_admissions,
      waiting: m.waiting_selection,
      to: admission,
      load: toSelect,
    },
    {
      key: ["admission", "enrol"],
      shown: useCanDecide(admission, "admission.application.convert"),
      label: m.nav_admissions,
      waiting: m.waiting_enrol,
      to: admission,
      load: toEnrol,
    },
  ];
}

export function useSchoolTopics(): WaitingTopic[] {
  const attendance = "/attendance/students";
  const books = "/assessment/gradebook";
  const cards = "/assessment/report-cards";
  const offersAttendance = useIsOffered(attendance);
  const marksClass = useCanWrite(attendance, "attendance.register.create");
  const leadsClass = useLeadsClass();
  const absences = "/attendance/leave";
  const inbox = "/messaging/inbox";
  const answers = useCanWrite(inbox, "communication.message.create");
  const letters = "/administration/letters";
  const graduation = "/administration/graduation";
  const handsIn = useCanWrite(cards, "grading.report_card.submit");
  return [
    {
      key: ["attendance", "registers"],
      shown: offersAttendance && marksClass && leadsClass,
      label: m.nav_attendance,
      waiting: m.waiting_registers,
      to: attendance,
      load: openRegisters,
    },
    {
      key: ["attendance", "leave"],
      shown: useIsOffered(absences) && leadsClass,
      label: m.nav_absence_requests,
      waiting: m.waiting_leave,
      to: absences,
      load: leavesToCheck,
    },
    {
      key: ["conversations", "new"],
      shown: answers,
      label: m.nav_conversations,
      waiting: m.waiting_conversations,
      to: inbox,
      load: newConversations,
    },
    {
      key: ["grading", "returned"],
      shown: useCanWrite(books, "grading.gradebook.submit"),
      label: m.nav_gradebook,
      waiting: m.waiting_returned,
      to: books,
      load: returnedBooks,
    },
    {
      key: ["grading", "hand-in"],
      shown: handsIn && leadsClass,
      label: m.nav_report_cards,
      waiting: m.waiting_hand_in,
      to: cards,
      load: reportsToHandIn,
    },
    {
      key: ["grading", "publish"],
      shown: useCanWrite(cards, "grading.report_card.publish"),
      label: m.nav_report_cards,
      waiting: m.waiting_publish,
      to: cards,
      load: reportsToPublish,
    },
    {
      key: ["office", "letters"],
      shown: useCanWrite(letters, "administration.letter.approve"),
      label: m.nav_letters,
      waiting: m.waiting_letters,
      to: letters,
      load: lettersToIssue,
    },
    {
      key: ["office", "graduations"],
      shown: useCanWrite(graduation, "administration.graduation.approve"),
      label: m.nav_graduation,
      waiting: m.waiting_graduation,
      to: graduation,
      load: graduationsToIssue,
    },
    {
      key: ["hr", "leave"],
      shown: useCanWrite("/hris/leave", "hr.leave.approve"),
      label: m.nav_leave_days,
      waiting: m.waiting_leave_days,
      to: "/hris/leave",
      load: leavesToDecide,
    },
    {
      key: ["payroll", "runs"],
      shown: useCanWrite("/payroll/runs", "payroll.run.approve"),
      label: m.nav_payroll_runs,
      waiting: m.waiting_pay_runs,
      to: "/payroll/runs",
      load: paysToApprove,
    },
    ...useSeats(),
  ];
}

/** Decisions about records that leave the school or come into it. */
export function useRecordTopics(): WaitingTopic[] {
  const privacy = "/integration/privacy";
  const api = "/integration/api";
  const offersApi = useIsOffered(api);
  const approvesKeys = useCanDecide(api, "integration.key.approve");
  return [
    {
      key: ["transfers", "incoming"],
      shown: useCanAct("/data-quality/transfers", "people.transfer.accept"),
      label: m.nav_student_transfers,
      to: "/data-quality/transfers",
      load: (unit) => incomingTransfers(unit, "pending"),
    },
    {
      key: ["privacy", "requests"],
      shown: useCanDecide(privacy, "privacy.request.update"),
      label: m.nav_privacy,
      waiting: m.waiting_requests,
      to: privacy,
      load: openRequests,
    },
    {
      key: ["integration", "keys"],
      shown: offersApi && approvesKeys,
      label: m.nav_api,
      waiting: m.waiting_api_keys,
      to: api,
      load: keysToApprove,
    },
  ];
}
