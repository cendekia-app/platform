import { formatCompact, formatRupiah } from "@cendekia/i18n";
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
  CHILD_TASKS,
} from "../hooks/demo-family";
import type { ChildProfile } from "../model/family-repository";

export type FamilyAudience = "guardian" | "student";

const PENDING_TASKS = CHILD_TASKS.filter((task) => task.status === "Belum").length;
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

const pageRoute = (who: FamilyAudience, guardianRoute: string, studentRoute: string) =>
  who === "guardian" ? guardianRoute : studentRoute;

export function buildFamilyStats(who: FamilyAudience, child: ChildProfile): ReactNode[] {
  return [
    <StatCard
      key="att"
      icon={FingerPrintIcon}
      title="Hadir bulan ini"
      value={`${CHILD_ATTENDANCE.present} / ${CHILD_ATTENDANCE.days}`}
      of="hari"
      facts={[
        { label: "Sakit, izin", value: CHILD_ATTENDANCE.sick + CHILD_ATTENDANCE.permit },
        { label: "Terlambat", value: CHILD_ATTENDANCE.late },
      ]}
      route={pageRoute(who, "/family-school/attendance", "/student-learning/schedule")}
    />,
    <StatCard
      key="grade"
      icon={AcademicCapIcon}
      title="Rata-rata nilai"
      value={CHILD_GRADE_AVG.toLocaleString("id-ID")}
      change={2.1}
      facts={[
        { label: "Tertinggi", value: "B. Inggris" },
        { label: "Perlu latihan", value: "MTK" },
      ]}
      route={pageRoute(who, "/family-school/report-card", "/student-learning/grades")}
    />,
    who === "guardian" ? (
      <StatCard
        key="bill"
        icon={BanknotesIcon}
        title="Tagihan berjalan"
        money={CHILD_BILLS.due}
        facts={[
          { label: "Jatuh tempo", value: CHILD_BILLS.dueDate },
          { label: "Item", value: 2 },
        ]}
        route="/family-fees/invoices"
      />
    ) : (
      <StatCard
        key="task"
        icon={ClipboardDocumentCheckIcon}
        title="Tugas aktif"
        value={PENDING_TASKS}
        of="belum dikumpul"
        facts={[
          { label: "Terdekat", value: "Hari ini" },
          { label: "Dinilai", value: 1 },
        ]}
        route="/student-learning/tasks"
      />
    ),
    <StatCard
      key="savings"
      icon={WalletIcon}
      title={who === "guardian" ? "Saldo tabungan" : "Saldoku"}
      money={child.balance}
      facts={[
        { label: "Masuk", value: formatRupiah(child.month.deposits) },
        { label: "Terpakai", value: formatRupiah(child.month.spent) },
      ]}
      route={pageRoute(who, "/family-savings/passbook", "/student-savings/history")}
    />,
  ];
}

export function ScheduleCard({ className }: { className?: string }) {
  return (
    <ChartCard
      className={className}
      icon={CalendarDaysIcon}
      title="Jadwal hari ini"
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
  return (
    <RowsCard
      className={className}
      icon={TASKS_ICON}
      title="Tugas"
      all="/student-learning/tasks"
      rows={CHILD_TASKS.map((task) => ({
        lead: task.subject,
        eyebrow: task.due,
        title: task.title,
        meta: <StatusWord>{task.status}</StatusWord>,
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
      title="Nilai per mapel"
      figure={CHILD_GRADE_AVG.toLocaleString("id-ID")}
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
      title="Kehadiran"
      figure={`${Math.round(pct)}%`}
    >
      <RadialGoal
        value={pct}
        height={180}
        label={`${CHILD_ATTENDANCE.streak} hari berturut-turut`}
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
      title={who === "guardian" ? "Jajan hari ini" : "Sisa jajanku"}
      money={left}
    >
      <div className="flex flex-col gap-3">
        <Progress value={(child.canteen.today / child.canteen.limit) * 100} />
        <MeterList
          rows={child.spending
            .filter((item) => item.amount > 0)
            .map((item) => ({
              label: item.name,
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
      title="Saldo tiap bulan"
      money={child.balance}
      change={11}
    >
      <BarCompare
        data={[...CHILD_MONTHLY]}
        current="value"
        names={{ value: "Saldo" }}
        format={formatRupiah}
        labelFormat={formatCompact}
        height={220}
      />
    </ChartCard>
  );
}

export function ExamsCard({ className }: { className?: string }) {
  return (
    <ChartCard
      className={className}
      icon={RectangleStackIcon}
      title="Ujian berikutnya"
      figure={CHILD_EXAMS.length}
    >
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
    </ChartCard>
  );
}

export function BillsCard({ className }: { className?: string }) {
  return (
    <RowsCard
      className={className}
      icon={BILLS_ICON}
      title="Tagihan"
      all="/family-fees/invoices"
      rows={CHILD_BILLS.items.map((bill) => ({
        lead: bill.code,
        eyebrow: bill.date,
        title: bill.title,
        meta: <StatusWord>{bill.status}</StatusWord>,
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
      title="Pengumuman"
      all="/family-school/announcements"
      rows={CHILD_NEWS.map((item) => ({
        lead: item.code,
        eyebrow: item.date,
        title: item.title,
        meta: <StatusWord>{item.status}</StatusWord>,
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
      title={who === "guardian" ? "Gerak tabungan" : "Uangku terbaru"}
      all={route}
      rows={CHILD_LEDGER.slice(0, 4).map((tx) => ({
        lead: TX_CODE[tx.category] ?? tx.category.slice(0, 3).toUpperCase(),
        eyebrow: `${tx.day}, ${tx.at}`,
        title: tx.title,
        meta: tx.status ? <StatusWord>{tx.status}</StatusWord> : undefined,
        value: `${tx.amount > 0 ? "+" : "−"}${formatRupiah(Math.abs(tx.amount))}`,
        route,
      }))}
    />
  );
}
