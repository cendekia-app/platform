import { formatNumber, formatRupiah, formatRupiahCompact } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { RadialGoal } from "@cendekia/ui/charts/radial-goal";
import { SegmentRing } from "@cendekia/ui/charts/segment-ring";
import { StackColumns } from "@cendekia/ui/charts/stack-columns";
import {
  BanknotesIcon,
  BuildingOffice2Icon,
  ChartBarSquareIcon,
  ChartPieIcon,
  CheckCircleIcon,
  IdentificationIcon,
  UserGroupIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";

import { ArrowRow } from "~/components/dashboard/arrow-row";
import { ChartCard } from "~/components/dashboard/chart-card";
import { ChipLegend } from "~/components/dashboard/chip-legend";
import { MeterList } from "~/components/dashboard/meter-list";
import { StatCard } from "~/components/dashboard/stat-card";
import { Block } from "~/components/page/page";

import type { FoundationOverview } from "../model/dashboard-repository";
import { toneOfLevel } from "../model/institution-tones";
import { formatPct, foundationTotals, monthName, pct } from "../model/overview-figures";

/** The foundation's institutions page, where each card and row leads. */
export const INSTITUTIONS_ROUTE = "/foundation-org/institutions";

const millions = (v: number) => (v ? `${formatNumber(v / 1_000_000, 0)} jt` : "0");

function FoundationStats({ overview: o }: { overview: FoundationOverview }) {
  const t = foundationTotals(o);
  const largest = o.institutions.toSorted((a, b) => b.balance - a.balance).slice(0, 2);
  return (
    <Block className="grid grid-cols-2 gap-3 @5xl:grid-cols-4">
      <StatCard
        icon={WalletIcon}
        title={m.dashboard_savings_held()}
        money={t.balance}
        change={o.balanceChange}
        facts={largest.map((i) => ({ label: i.level, value: `${t.share(i.balance)}%` }))}
        route={INSTITUTIONS_ROUTE}
      />
      <StatCard
        icon={BuildingOffice2Icon}
        title={m.dashboard_billing_paid()}
        value={formatPct(o.billingPaid)}
        of={monthName(o.month)}
        change={o.billingChange}
        facts={[
          { label: m.dashboard_highest(), value: t.highest?.level ?? "–" },
          { label: m.dashboard_lowest(), value: t.lowest?.level ?? "–" },
        ]}
        route={INSTITUTIONS_ROUTE}
      />
      <StatCard
        icon={UserGroupIcon}
        title={m.dashboard_students()}
        value={formatNumber(t.students)}
        change={o.studentsChange}
        facts={[
          { label: m.dashboard_present_today(), value: formatPct(o.attendanceToday) },
          { label: m.dashboard_staff(), value: formatNumber(t.staff) },
        ]}
      />
      <StatCard
        icon={CheckCircleIcon}
        title={m.dashboard_day_closed()}
        value={m.dashboard_x_of_y({ done: t.closed, total: o.institutions.length })}
        facts={[
          { label: m.dashboard_still_open(), value: t.open.map((i) => i.level).join(", ") || "–" },
          { label: m.dashboard_close_by(), value: o.closeBy },
        ]}
        route={INSTITUTIONS_ROUTE}
      />
    </Block>
  );
}

function BalanceCharts({ overview: o }: { overview: FoundationOverview }) {
  const t = foundationTotals(o);
  const series = o.institutions.map((i) => ({
    key: i.id,
    name: i.level,
    tone: toneOfLevel(i.level),
  }));
  return (
    <Block className="grid gap-3 @5xl:grid-cols-12">
      <ChartCard
        className="@5xl:col-span-8"
        icon={ChartBarSquareIcon}
        title={m.dashboard_balance_by_institution()}
        money={t.balance}
        change={o.balanceChange}
      >
        <ChipLegend
          className="mb-3"
          items={series.map((s, i) => ({
            label: s.name,
            tone: s.tone,
            value: formatRupiahCompact(o.institutions[i]?.balance ?? 0),
          }))}
        />
        <StackColumns
          data={o.monthly}
          series={series}
          format={formatRupiah}
          yFormat={millions}
          height={250}
          legend={false}
        />
      </ChartCard>
      <ChartCard
        className="@5xl:col-span-4"
        icon={ChartPieIcon}
        title={m.dashboard_share_by_institution()}
        word={m.dashboard_institutions({ count: o.institutions.length })}
      >
        <SegmentRing
          data={o.institutions.map((i) => ({
            name: i.level,
            value: i.balance,
            tone: toneOfLevel(i.level),
          }))}
          format={formatRupiah}
          height={230}
          center={{ label: m.dashboard_total(), value: formatRupiahCompact(t.balance) }}
        />
        <ChipLegend
          className="mt-4"
          items={o.institutions.map((i) => ({
            label: i.level,
            tone: toneOfLevel(i.level),
            value: `${t.share(i.balance)}%`,
          }))}
        />
      </ChartCard>
    </Block>
  );
}

function Institutions({ overview: o }: { overview: FoundationOverview }) {
  return (
    <Block className="grid gap-3 @5xl:grid-cols-12">
      <ChartCard
        className="@5xl:col-span-8"
        icon={BuildingOffice2Icon}
        title={m.dashboard_institutions_title()}
        all={INSTITUTIONS_ROUTE}
      >
        {o.institutions.map((i) => (
          <ArrowRow
            key={i.id}
            route={INSTITUTIONS_ROUTE}
            lead={{ org: i.name }}
            eyebrow={m.dashboard_institution_pulse({
              students: formatNumber(i.students),
              attendance: formatPct(i.attendance),
            })}
            title={i.name}
            status={
              i.closedAt
                ? { label: m.dashboard_closed_at({ time: i.closedAt }), tone: "success" }
                : { label: m.dashboard_cash_open(), tone: "warning" }
            }
            valueLabel={m.dashboard_billing_paid()}
            value={formatPct(i.billingPaid)}
          />
        ))}
      </ChartCard>
      <ChartCard
        className="@5xl:col-span-4"
        icon={ChartBarSquareIcon}
        title={m.dashboard_report_cards_ready()}
        word={m.dashboard_semester_odd()}
      >
        <MeterList
          rows={o.institutions.map((i) => ({
            label: i.name,
            value: pct(i.reportCards.ready, i.reportCards.classes),
            reading: m.dashboard_x_of_y_rombels({
              done: i.reportCards.ready,
              total: i.reportCards.classes,
            }),
          }))}
        />
      </ChartCard>
    </Block>
  );
}

function FoundationPeople({ overview: o }: { overview: FoundationOverview }) {
  const t = foundationTotals(o);
  const byOverdue = o.institutions.toSorted((a, b) => b.overdue60 - a.overdue60);
  const certified = pct(o.certifiedTeachers.certified, o.certifiedTeachers.total);
  return (
    <Block className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-12">
      <ChartCard
        className="@5xl:col-span-4"
        icon={UserGroupIcon}
        title={m.dashboard_students_by_level()}
        figure={formatNumber(t.students)}
      >
        <MeterList
          rows={o.institutions.map((i) => ({
            label: i.level,
            value: pct(i.students, t.students),
            reading: formatNumber(i.students),
          }))}
        />
      </ChartCard>
      <ChartCard
        className="@5xl:col-span-4"
        icon={IdentificationIcon}
        title={m.dashboard_certified_teachers()}
        figure={formatPct(Math.round(certified))}
      >
        <RadialGoal
          value={certified}
          height={180}
          label={m.dashboard_of_teachers({ count: o.certifiedTeachers.total })}
        />
      </ChartCard>
      <ChartCard
        className="@3xl:col-span-2 @5xl:col-span-4"
        icon={BanknotesIcon}
        title={m.dashboard_receivables_60()}
        money={t.overdue60}
      >
        <MeterList
          rows={byOverdue.map((i, n) => ({
            label: i.level,
            value: pct(i.overdue60, t.overdue60),
            reading: formatRupiahCompact(i.overdue60),
            tone: n === 0 ? "warning" : undefined,
          }))}
        />
      </ChartCard>
    </Block>
  );
}

/**
 * The foundation's Ringkasan (spec 0004): every institution side by side on money, billing, report cards and people,
 * and whether each closed its day.
 */
export function FoundationDashboard({ overview }: { overview: FoundationOverview }) {
  return (
    <>
      <FoundationStats overview={overview} />
      <BalanceCharts overview={overview} />
      <Institutions overview={overview} />
      <FoundationPeople overview={overview} />
    </>
  );
}
