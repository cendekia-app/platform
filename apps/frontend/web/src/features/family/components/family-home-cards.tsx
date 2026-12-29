import { formatNumber, formatCompact, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { BarCompare } from "@cendekia/ui/charts/bar-compare";
import { RadialGoal } from "@cendekia/ui/charts/radial-goal";
import { Progress } from "@cendekia/ui/components/progress";
import {
  AcademicCapIcon,
  ArrowsRightLeftIcon,
  BanknotesIcon,
  CalendarDaysIcon,
  ChartBarIcon,
  ClipboardDocumentCheckIcon,
  FingerPrintIcon,
  MegaphoneIcon,
  RectangleStackIcon,
  ShoppingBagIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import type { ReactNode } from "react";

import { RowsCard } from "~/components/common/rows-card";
import { ChartCard } from "~/components/dashboard/chart-card";
import { MeterList } from "~/components/dashboard/meter-list";
import { StatCard } from "~/components/dashboard/stat-card";
import { Timeline } from "~/components/dashboard/timeline";
import { StatusWord } from "~/components/display/status-word";
import type { BentoItem } from "~/components/page/bento";
import type { PagePath } from "~/lib/page-path";

import {
  CHILD_ATTENDANCE,
  CHILD_BILLS,
  CHILD_EXAMS,
  CHILD_GRADE_AVG,
  CHILD_GRADES,
  CHILD_LEDGER,
  CHILD_MONTHLY,
  CHILD_NEWS,
  CHILD_SCHEDULE,
  useFamilyState,
  taskStatus,
} from "../hooks/demo-family";
import { type FamilySnapshot, monthlyChange, type ChildProfile } from "../model/family-repository";
import { categoryLabel, transactionStatus } from "./transaction-labels";

export type FamilyAudience = "guardian" | "student";

export type IsOn = (ref: { module: string; part?: string }) => boolean;
export function portalVisibility(who: FamilyAudience, isOn?: IsOn) {
  const enabled = (module: string, part?: string) => isOn?.({ module, part }) ?? false;
  const savings = enabled("finance", "savings");
  const learning = enabled("learning");
  return {
    attendance: enabled("attendance"),
    grades: who === "guardian" ? enabled("grading") : learning,
    bills: enabled("finance", "fees"),
    news: enabled("communication"),
    tasks: learning,
    schedule: learning,
    exams: learning,
    savings,
    recent: savings,
    upcoming: savings,
    canteen: savings && enabled("canteen"),
  };
}
type Visibility = ReturnType<typeof portalVisibility>;
export function visibleCards(items: BentoItem[], visible: Visibility) {
  return items.filter((item) => visible[item.key as keyof Visibility]);
}

const TASKS_ICON = <ClipboardDocumentCheckIcon />;
const BILLS_ICON = <BanknotesIcon />;
const NEWS_ICON = <MegaphoneIcon />;
const RECENT_ICON = <ArrowsRightLeftIcon />;
const TX_CODE: Record<string, string> = {
  Kantin: "KTN",
  Setoran: "STR",
  "Tarik tunai": "TRK",
  "Seragam & buku": "BKU",
  "Kegiatan sekolah": "KGT",
};

const pageRoute = (who: FamilyAudience, guardianRoute: PagePath, studentRoute: PagePath) =>
  who === "guardian" ? guardianRoute : studentRoute;

export function buildFamilyStats(
  who: FamilyAudience,
  child: ChildProfile,
  visible: Visibility,
  tasks: FamilySnapshot["tasks"] = [],
): ReactNode[] {
  return [
    visible.attendance && (
      <StatCard
        key="att"
        icon={FingerPrintIcon}
        title={m.portal_present_this_month()}
        value={`${CHILD_ATTENDANCE.present} / ${CHILD_ATTENDANCE.days}`}
        of={m.portal_days()}
        facts={[
          {
            label: m.portal_sick_or_excused(),
            value: CHILD_ATTENDANCE.sick + CHILD_ATTENDANCE.permit,
          },
          { label: m.portal_late(), value: CHILD_ATTENDANCE.late },
        ]}
        route={who === "guardian" ? "/family-school/attendance" : undefined}
      />
    ),
    visible.grades && (
      <StatCard
        key="grade"
        icon={AcademicCapIcon}
        title={m.portal_average_grade()}
        value={formatNumber(CHILD_GRADE_AVG)}
        change={2.1}
        facts={[
          { label: m.portal_highest(), value: "B. Inggris" },
          { label: m.portal_needs_practice(), value: "MTK" },
        ]}
        route={pageRoute(who, "/family-school/report-card", "/student-learning/grades")}
      />
    ),
    who === "guardian"
      ? visible.bills && (
          <StatCard
            key="bill"
            icon={BanknotesIcon}
            title={m.portal_current_bills()}
            money={CHILD_BILLS.due}
            facts={[
              { label: m.portal_due_date(), value: CHILD_BILLS.dueDate },
              { label: m.portal_items(), value: 2 },
            ]}
            route="/family-fees/invoices"
          />
        )
      : visible.tasks && (
          <StatCard
            key="task"
            icon={ClipboardDocumentCheckIcon}
            title={m.portal_active_assignments()}
            value={tasks.filter((task) => task.status === "Belum").length}
            of={m.portal_pending()}
            facts={[
              {
                label: m.portal_next_due(),
                value: tasks.find((task) => task.status === "Belum")?.due ?? "—",
              },
              {
                label: m.portal_graded(),
                value: tasks.filter((task) => task.status === "Dinilai").length,
              },
            ]}
            route="/student-learning/tasks"
          />
        ),
    visible.savings && (
      <StatCard
        key="savings"
        icon={WalletIcon}
        title={who === "guardian" ? m.portal_savings_balance() : m.portal_my_balance()}
        money={child.balance}
        facts={[
          { label: m.portal_in(), value: formatRupiah(child.month.deposits) },
          { label: m.portal_spent(), value: formatRupiah(child.month.spent) },
        ]}
        route={pageRoute(who, "/family-savings/passbook", "/student-savings/history")}
      />
    ),
  ].filter(Boolean);
}

export function ScheduleCard({ className }: { className?: string }) {
  return (
    <ChartCard
      className={className}
      icon={CalendarDaysIcon}
      title={m.portal_today_s_schedule()}
      figure={CHILD_SCHEDULE.length}
    >
      <Timeline
        current="s3"
        items={CHILD_SCHEDULE.map((entry) => ({
          id: entry.id,
          time: entry.time,
          title: entry.title,
          meta: entry.meta,
          route: "/student-learning/schedule",
        }))}
      />
    </ChartCard>
  );
}

export function TasksCard({ className }: { className?: string }) {
  const { tasks } = useFamilyState();
  return (
    <RowsCard
      className={className}
      icon={TASKS_ICON}
      title={m.portal_assignments()}
      all="/student-learning/tasks"
      rows={tasks.map((task) => ({
        lead: task.subject,
        eyebrow: task.due,
        title: task.title,
        meta: <StatusWord>{taskStatus(task.status)}</StatusWord>,
        value: task.score || undefined,
        route: "/student-learning/tasks",
      }))}
    />
  );
}

export function GradesCard({ className }: { className?: string }) {
  return (
    <ChartCard
      className={className}
      icon={ChartBarIcon}
      title={m.portal_grades_by_subject()}
      figure={formatNumber(CHILD_GRADE_AVG)}
      change={2.1}
    >
      <MeterList
        rows={CHILD_GRADES.map((grade) => ({
          label: grade.subject,
          value: grade.score,
          reading: String(grade.score),
          tone: grade.score < 85 ? "warning" : undefined,
        }))}
      />
    </ChartCard>
  );
}

export function AttendanceCard({ className }: { className?: string }) {
  const pct = (CHILD_ATTENDANCE.present / CHILD_ATTENDANCE.days) * 100;
  return (
    <ChartCard
      className={className}
      icon={FingerPrintIcon}
      title={m.portal_attendance()}
      figure={`${Math.round(pct)}%`}
    >
      <RadialGoal
        value={pct}
        height={180}
        label={m.portal_streak({ count: CHILD_ATTENDANCE.streak })}
      />
    </ChartCard>
  );
}

export function CanteenCard({
  who,
  child,
  className,
}: {
  who: FamilyAudience;
  child: ChildProfile;
  className?: string;
}) {
  const left = child.canteen.limit - child.canteen.today;
  return (
    <ChartCard
      className={className}
      icon={ShoppingBagIcon}
      title={
        who === "guardian" ? m.portal_canteen_spending_today() : m.portal_my_remaining_allowance()
      }
      money={left}
    >
      <div className="flex flex-col gap-3">
        <Progress value={(child.canteen.today / child.canteen.limit) * 100} />
        <MeterList
          rows={child.spending
            .filter((item) => item.amount > 0)
            .map((item) => ({
              label: categoryLabel(item.name),
              value: (item.amount / child.month.spent) * 100,
              reading: formatRupiah(item.amount),
            }))}
        />
      </div>
    </ChartCard>
  );
}

export function SavingsCard({ child, className }: { child: ChildProfile; className?: string }) {
  return (
    <ChartCard
      className={className}
      icon={WalletIcon}
      title={m.portal_monthly_balance()}
      money={child.balance}
      change={monthlyChange(CHILD_MONTHLY)}
    >
      <BarCompare
        data={[...CHILD_MONTHLY]}
        current="value"
        names={{ value: m.portal_balance() }}
        format={formatRupiah}
        labelFormat={formatCompact}
        height={220}
      />
    </ChartCard>
  );
}

export function ExamsCard({
  className,
  guardian = false,
}: {
  className?: string;
  guardian?: boolean;
}) {
  return (
    <ChartCard
      className={className}
      icon={RectangleStackIcon}
      title={m.portal_upcoming_exams()}
      figure={CHILD_EXAMS.length}
    >
      {guardian ? (
        <ul className="flex flex-col gap-3">
          {CHILD_EXAMS.map((exam) => (
            <li key={exam.id}>
              <p>{exam.title}</p>
              <p className="text-sm text-muted-foreground">
                {exam.time} {exam.meta}
              </p>
            </li>
          ))}
        </ul>
      ) : (
        <Timeline
          current="e1"
          items={CHILD_EXAMS.map((exam) => ({
            id: exam.id,
            time: exam.time,
            title: exam.title,
            meta: exam.meta,
            route: "/student-learning/exams",
          }))}
        />
      )}
    </ChartCard>
  );
}

export function BillsCard({ className }: { className?: string }) {
  return (
    <RowsCard
      className={className}
      icon={BILLS_ICON}
      title={m.portal_bills()}
      all="/family-fees/invoices"
      rows={CHILD_BILLS.items.map((bill) => ({
        lead: bill.code,
        eyebrow: bill.date,
        title: bill.title,
        meta: (
          <StatusWord>{bill.status === "Lunas" ? m.portal_paid() : m.portal_waiting()}</StatusWord>
        ),
        value: formatRupiah(bill.amount),
        route: "/family-fees/invoices",
      }))}
    />
  );
}

export function NewsCard({ className }: { className?: string }) {
  return (
    <RowsCard
      className={className}
      icon={NEWS_ICON}
      title={m.portal_announcements()}
      all="/family-school/announcements"
      rows={CHILD_NEWS.map((item) => ({
        lead: item.code,
        eyebrow: item.date,
        title: item.title,
        meta: <StatusWord>{item.status === "Baru" ? m.portal_new() : m.portal_info()}</StatusWord>,
        route: "/family-school/announcements",
      }))}
    />
  );
}

export function RecentCard({ who, className }: { who: FamilyAudience; className?: string }) {
  const route = pageRoute(who, "/family-savings/passbook", "/student-savings/history");
  return (
    <RowsCard
      className={className}
      icon={RECENT_ICON}
      title={who === "guardian" ? m.portal_savings_activity() : m.portal_my_recent_transactions()}
      all={route}
      rows={CHILD_LEDGER.slice(0, 4).map((tx) => ({
        lead: TX_CODE[tx.category] ?? tx.category.slice(0, 3).toUpperCase(),
        eyebrow: `${tx.day}, ${tx.at}`,
        title: tx.title,
        meta: tx.status ? <StatusWord>{transactionStatus(tx.status)}</StatusWord> : undefined,
        value: `${tx.amount > 0 ? "+" : "−"}${formatRupiah(Math.abs(tx.amount))}`,
        route,
      }))}
    />
  );
}
