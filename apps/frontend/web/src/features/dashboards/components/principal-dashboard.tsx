import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { AreaTrend } from "@cendekia/ui/charts/area-trend";
import { Heatmap } from "@cendekia/ui/charts/heatmap";
import { PillBars } from "@cendekia/ui/charts/pill-bars";
import {
  AcademicCapIcon,
  CalendarDaysIcon,
  CheckBadgeIcon as CheckBadgeOutline,
  PresentationChartLineIcon,
  TableCellsIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";

import { ArrowRow } from "~/components/dashboard/arrow-row";
import { ChartCard } from "~/components/dashboard/chart-card";
import { MeterList, type MeterRow } from "~/components/dashboard/meter-list";
import { toneOf } from "~/components/dashboard/status-tone";
import { Timeline } from "~/components/dashboard/timeline";
import { Block } from "~/components/page/page";

import { usePeriod } from "../hooks/use-period";
import type { BlockModule, SchoolOverview } from "../model/dashboard-repository";
import {
  attendanceHeat,
  formatPct,
  meanAttendance,
  monthName,
  pct,
  rombelCount,
  schoolAverage,
  waitingCount,
  weekdayName,
  dayOfMonth,
} from "../model/overview-figures";
import { periodLabel } from "../model/period";
import { type IsOn, SCHOOL_BLOCKS } from "../model/school-blocks";
import { SchoolStats } from "./school-stats";

const percent = (v: number) => `${v}%`;

function AttendanceTrend({ overview, wide }: { overview: SchoolOverview; wide: boolean }) {
  const period = usePeriod();
  const series = [
    ...(period.compare
      ? [{ key: "prior", name: m.dashboard_prior_period(), tone: "warm" as const }]
      : []),
    { key: "value", name: m.dashboard_this_period(), tone: "blue" as const },
  ];
  return (
    <ChartCard
      className={wide ? "@5xl:col-span-12" : "@5xl:col-span-8"}
      icon={PresentationChartLineIcon}
      title={m.dashboard_attendance_over({ period: periodLabel(period).toLowerCase() })}
      figure={formatPct(meanAttendance(overview))}
      change={period.compare ? overview.attendance.change : null}
    >
      <AreaTrend
        data={overview.attendance.daily}
        series={series}
        format={formatPct}
        yFormat={percent}
        fromZero={false}
        height={260}
      />
    </ChartCard>
  );
}

function DecisionQueue({
  overview,
  isOn,
  wide,
}: {
  overview: SchoolOverview;
  isOn: IsOn;
  wide: boolean;
}) {
  const queue = overview.queue.filter((q) => isOn(q));
  if (queue.length === 0) return null;
  return (
    <ChartCard
      className={wide ? "@5xl:col-span-12" : "@5xl:col-span-4"}
      icon={CheckBadgeOutline}
      title={m.dashboard_waiting_decision()}
      figure={waitingCount(queue)}
    >
      <Timeline items={queue} current={queue[0]?.id} />
    </ChartCard>
  );
}

function moneyRows(o: SchoolOverview, isOn: IsOn): MeterRow[] {
  const billed = pct(o.billing.paid, o.billing.billed);
  const bos = pct(o.bos.spent, o.bos.ceiling);
  const overdue = pct(o.billing.overdue60, o.billing.billed);
  const rows: (MeterRow & { ref: BlockModule })[] = [
    {
      ref: SCHOOL_BLOCKS.billing,
      label: m.dashboard_billing_paid(),
      value: billed,
      reading: formatPct(billed),
    },
    {
      ref: SCHOOL_BLOCKS.bos,
      label: m.dashboard_bos_absorbed(),
      value: bos,
      reading: formatPct(bos),
    },
    {
      ref: SCHOOL_BLOCKS.savings,
      label: m.dashboard_students_saving(),
      value: o.savings.participation,
      reading: formatPct(o.savings.participation),
    },
    {
      ref: SCHOOL_BLOCKS.billing,
      label: m.dashboard_receivables_60(),
      value: overdue,
      reading: formatPct(overdue),
      tone: "warning",
    },
  ];
  return rows.filter((r) => isOn(r.ref));
}

function SchoolResults({ overview, isOn }: { overview: SchoolOverview; isOn: IsOn }) {
  const money = moneyRows(overview, isOn);
  return (
    <Block className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-12">
      {isOn(SCHOOL_BLOCKS.reportCards) && (
        <ChartCard
          className="@5xl:col-span-4"
          icon={AcademicCapIcon}
          title={m.dashboard_grade_by_level()}
          figure={schoolAverage(overview)}
        >
          <PillBars rows={overview.grades.map((g) => ({ ...g, tag: String(g.value) }))} />
        </ChartCard>
      )}
      {isOn(SCHOOL_BLOCKS.attendance) && (
        <ChartCard
          className="@5xl:col-span-4"
          icon={TableCellsIcon}
          title={m.dashboard_attendance_by_rombel()}
          word={m.dashboard_rombels({ count: formatNumber(rombelCount(overview)) })}
        >
          <Heatmap series={attendanceHeat(overview)} height={250} unit="%" />
        </ChartCard>
      )}
      {money.length > 0 && (
        <ChartCard
          className="@3xl:col-span-2 @5xl:col-span-4"
          icon={WalletIcon}
          title={m.dashboard_school_money()}
          word={monthName(overview.month)}
        >
          <MeterList rows={money} />
        </ChartCard>
      )}
    </Block>
  );
}

function Agenda({ overview }: { overview: SchoolOverview }) {
  return (
    <Block className="grid gap-3 @5xl:grid-cols-12">
      <ChartCard
        className="@5xl:col-span-12"
        icon={CalendarDaysIcon}
        title={m.dashboard_agenda()}
        all="/calendar"
      >
        {overview.agenda.map((a) => (
          <ArrowRow
            key={a.id}
            route="/calendar"
            lead={{ code: dayOfMonth(a.date) }}
            eyebrow={`${weekdayName(a.date)}, ${a.time}`}
            title={a.title}
            status={{ label: a.status, tone: toneOf(a.status) }}
            value={a.place}
          />
        ))}
      </ChartCard>
    </Block>
  );
}

/**
 * The principal's Ringkasan (spec 0013, 0014): the whole school on one page. Every block comes from one module and
 * disappears when the school has not bought it, so a school on Presensi and Rapor alone sees a complete page, not a
 * savings page with gaps.
 */
export function PrincipalDashboard({ overview, isOn }: { overview: SchoolOverview; isOn: IsOn }) {
  const attendance = isOn(SCHOOL_BLOCKS.attendance);
  const queued = overview.queue.some((q) => isOn(q));
  return (
    <>
      <SchoolStats overview={overview} isOn={isOn} />
      {(attendance || queued) && (
        <Block className="grid gap-3 @5xl:grid-cols-12">
          {attendance && <AttendanceTrend overview={overview} wide={!queued} />}
          <DecisionQueue overview={overview} isOn={isOn} wide={!attendance} />
        </Block>
      )}
      <SchoolResults overview={overview} isOn={isOn} />
      {overview.agenda.length > 0 && <Agenda overview={overview} />}
    </>
  );
}
