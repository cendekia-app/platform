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
import { Bento, type BentoItem } from "~/components/page/bento";

import type { BlockModule, SchoolAttendance, SchoolOverview } from "../model/dashboard-repository";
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

function AttendanceTrend({
  attendance,
  className,
}: {
  attendance: SchoolAttendance;
  className: string;
}) {
  const { period, daily, trendChange } = attendance;
  if (daily === null)
    return (
      <ChartCard
        className={className}
        icon={PresentationChartLineIcon}
        title={m.dashboard_attendance()}
      >
        <p className="text-sm text-muted-foreground">{m.dashboard_unavailable()}</p>
      </ChartCard>
    );
  const series = [
    ...(trendChange !== null
      ? [{ key: "prior", name: m.dashboard_prior_period(), tone: "warm" as const }]
      : []),
    { key: "value", name: m.dashboard_this_period(), tone: "blue" as const },
  ];
  return (
    <ChartCard
      className={className}
      icon={PresentationChartLineIcon}
      title={
        period
          ? m.dashboard_attendance_over({ period: periodLabel(period).toLowerCase() })
          : m.dashboard_attendance()
      }
      figure={formatPct(meanAttendance(daily))}
      change={trendChange}
      changeUnit="percentage-points"
    >
      <AreaTrend
        data={daily}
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
  queue,
  className,
}: {
  queue: SchoolOverview["queue"];
  className: string;
}) {
  return (
    <ChartCard
      className={className}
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

/** The school's results cards, each from its own module, as bento cards. */
function resultCards(overview: SchoolOverview, isOn: IsOn): BentoItem[] {
  const money = moneyRows(overview, isOn);
  const { attendance } = overview;
  const cards: (BentoItem | false)[] = [
    isOn(SCHOOL_BLOCKS.reportCards) && {
      key: "grades",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="grades"
          className={className}
          icon={AcademicCapIcon}
          title={m.dashboard_grade_by_level()}
          figure={schoolAverage(overview)}
        >
          <PillBars rows={overview.grades.map((g) => ({ ...g, tag: String(g.value) }))} />
        </ChartCard>
      ),
    },
    attendance !== null &&
      isOn(SCHOOL_BLOCKS.attendance) && {
        key: "attendance-heat",
        size: "narrow",
        render: (className) => (
          <ChartCard
            key="attendance-heat"
            className={className}
            icon={TableCellsIcon}
            title={m.dashboard_attendance_by_rombel()}
            word={m.dashboard_rombels({ count: formatNumber(rombelCount(attendance)) })}
          >
            <Heatmap
              label={m.dashboard_attendance_by_rombel()}
              series={attendanceHeat(attendance)}
              height={250}
              unit="%"
            />
          </ChartCard>
        ),
      },
    money.length > 0 && {
      key: "money",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="money"
          className={className}
          icon={WalletIcon}
          title={m.dashboard_school_money()}
          word={monthName(overview.month)}
        >
          <MeterList rows={money} />
        </ChartCard>
      ),
    },
  ];
  return cards.filter((c) => c !== false);
}

function Agenda({ overview, className }: { overview: SchoolOverview; className: string }) {
  return (
    <ChartCard
      className={className}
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
  );
}

/**
 * The principal's Ringkasan (spec 0013, 0014): the whole school on one page. Every block comes from one module and
 * disappears when the school has not bought it, so a school on Presensi and Rapor alone sees a complete page, not a
 * savings page with gaps.
 */
export function PrincipalDashboard({ overview, isOn }: { overview: SchoolOverview; isOn: IsOn }) {
  const queue = overview.queue.filter((q) => isOn(q));
  const { attendance } = overview;
  const cards: (BentoItem | false)[] = [
    attendance !== null &&
      isOn(SCHOOL_BLOCKS.attendance) && {
        key: "attendance",
        size: "wide",
        render: (className) => (
          <AttendanceTrend key="attendance" attendance={attendance} className={className} />
        ),
      },
    queue.length > 0 && {
      key: "queue",
      size: "narrow",
      render: (className) => <DecisionQueue key="queue" queue={queue} className={className} />,
    },
    ...resultCards(overview, isOn),
    overview.agenda.length > 0 && {
      key: "agenda",
      size: "wide",
      render: (className) => <Agenda key="agenda" overview={overview} className={className} />,
    },
  ];
  return (
    <>
      <SchoolStats overview={overview} isOn={isOn} />
      <Bento items={cards.filter((c) => c !== false)} />
    </>
  );
}
