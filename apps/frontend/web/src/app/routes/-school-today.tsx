import { m } from "@cendekia/i18n/messages";
import { Block } from "@cendekia/ui/components/page";
import {
  BanknotesIcon,
  DocumentTextIcon,
  FingerPrintIcon,
  UserPlusIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";

import { Figures, type FigureTopic } from "~/components/dashboard/figures";
import { intakeFigure } from "~/features/admission";
import { attendanceFigure, ClassesToday } from "~/features/attendance";
import { ComingUp } from "~/features/calendar";
import { feeFigure } from "~/features/fees";
import { reportFigure } from "~/features/grading";
import { savingsFigure } from "~/features/reports";
import { useCanWrite, useIsOffered, useReadPermission } from "~/features/shell";
import { LessonsToday } from "~/features/timetable";

/** What the school has and this person may read: both decide, so nobody gets a card that cannot open. */
function useReads(route: string, permission: string) {
  const offered = useIsOffered(route);
  const reads = useReadPermission(permission);
  return offered && reads;
}

/**
 * The school today (spec 0056): a figure from each module, then the classes and the coming two weeks. Every card is read from the
 * module that owns it, so it follows that module's permission, switch and scope.
 */
export function SchoolToday({ unit }: { unit: string }) {
  const attendance = useReads("/attendance/students", "attendance.register.read");
  const calendar = useReads("/calendar", "roster.school_event.read");
  const journal = useReads("/curriculum/journal", "academic.journal.read");
  const writesJournal = useCanWrite("/curriculum/journal", "academic.journal.update");
  const topics: FigureTopic[] = [
    {
      key: ["attendance", "today"],
      shown: attendance,
      icon: FingerPrintIcon,
      title: m.dashboard_present_today,
      route: "/attendance/students",
      load: attendanceFigure,
    },
    {
      key: ["fees", "month"],
      shown: useReads("/billing/receivables", "finance.fee_aging.read"),
      icon: BanknotesIcon,
      title: m.dashboard_fees_received,
      route: "/billing/receivables",
      load: feeFigure,
    },
    {
      key: ["cash", "held"],
      shown: useReads("/bookkeeping/reconciliation", "finance.reconciliation.read"),
      icon: WalletIcon,
      title: m.foundation_savings,
      route: "/bookkeeping/reconciliation",
      load: savingsFigure,
    },
    {
      key: ["grading", "reports"],
      shown: useReads("/assessment/report-cards", "grading.report_card.read"),
      icon: DocumentTextIcon,
      title: m.dashboard_reports_out,
      route: "/assessment/report-cards",
      load: reportFigure,
    },
    {
      key: ["admission", "open"],
      shown: useReads("/admissions/waves", "admission.intake.read"),
      icon: UserPlusIcon,
      title: m.dashboard_applicants,
      route: "/admissions/waves",
      load: intakeFigure,
    },
  ];
  return (
    <>
      <Figures unit={unit} topics={topics} />
      <Block className="grid items-start gap-3 empty:hidden @3xl:grid-cols-2">
        {journal && <LessonsToday unit={unit} canWrite={writesJournal} />}
        {attendance && <ClassesToday unit={unit} />}
        {calendar && <ComingUp unit={unit} />}
      </Block>
    </>
  );
}
