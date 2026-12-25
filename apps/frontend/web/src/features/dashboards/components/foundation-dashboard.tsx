import {
  formatCompact,
  formatDate,
  formatNumber,
  formatRupiah,
  formatRupiahCompact,
} from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { RadialGoal } from "@cendekia/ui/charts/radial-goal";
import { SegmentRing } from "@cendekia/ui/charts/segment-ring";
import { StackColumns } from "@cendekia/ui/charts/stack-columns";
import { Block } from "@cendekia/ui/components/page";
import { cn } from "@cendekia/ui/lib/utils";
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
import { Bento, type BentoItem } from "~/components/page/bento";

import type { FoundationOverview } from "../model/dashboard-repository";
import { toneOfLevel } from "../model/institution-tones";
import { formatPct, foundationTotals, monthYearName, pct } from "../model/overview-figures";

/** The foundation's institutions page, where each card and row leads. */
export const INSTITUTIONS_ROUTE = "/foundation-org/institutions";

type Totals = ReturnType<typeof foundationTotals>;
type DashboardProps = { overview: FoundationOverview; totals: Totals };

const STAT_COLUMNS: Record<number, string> = {
  1: "grid-cols-1",
  2: "grid-cols-2",
  3: "grid-cols-2 *:last:col-span-2 @5xl:grid-cols-3 @5xl:*:last:col-span-1",
  4: "grid-cols-2 @5xl:grid-cols-4",
};

function FoundationStats({ overview: o, totals: t }: DashboardProps) {
  const largest = t.savings.toSorted((a, b) => b.balance - a.balance).slice(0, 2);
  const cardCount = 1 + (t.balance === null ? 0 : 2) + (t.billingPaid === null ? 0 : 1);
  return (
    <Block className={cn("grid gap-3", STAT_COLUMNS[cardCount])}>
      {t.balance !== null && (
        <StatCard
          icon={WalletIcon}
          title={m.dashboard_savings_held()}
          money={t.balance}
          facts={largest.map((i) => ({ label: i.name, value: `${t.share(i.balance)}%` }))}
          route={INSTITUTIONS_ROUTE}
        />
      )}
      {t.billingPaid !== null && (
        <StatCard
          icon={BuildingOffice2Icon}
          title={m.dashboard_billing_paid()}
          value={formatPct(t.billingPaid)}
          of={monthYearName(o.month)}
          facts={[
            { label: m.dashboard_highest(), value: t.highest?.name ?? "–" },
            { label: m.dashboard_lowest(), value: t.lowest?.name ?? "–" },
          ]}
          route={INSTITUTIONS_ROUTE}
        />
      )}
      <StatCard
        icon={UserGroupIcon}
        title={m.dashboard_students()}
        value={formatNumber(t.students)}
        facts={[
          ...(t.attendanceToday === null
            ? []
            : [{ label: m.dashboard_snapshot_attendance(), value: formatPct(t.attendanceToday) }]),
          { label: m.dashboard_staff(), value: formatNumber(t.staff) },
        ]}
      />
      {t.savings.length > 0 && (
        <StatCard
          icon={CheckCircleIcon}
          title={m.dashboard_day_closed()}
          value={m.dashboard_x_of_y({ done: t.closed, total: t.savings.length })}
          facts={[
            { label: m.dashboard_still_open(), value: t.open.map((i) => i.name).join(", ") || "–" },
            { label: m.dashboard_close_by(), value: o.closeBy },
          ]}
          route={INSTITUTIONS_ROUTE}
        />
      )}
    </Block>
  );
}

function balanceCards(o: FoundationOverview, t: Totals): BentoItem[] {
  const { balance, savings } = t;
  if (balance === null) return [];
  const series = savings.map((i) => ({ key: i.id, name: i.name, tone: toneOfLevel(i.level) }));
  return [
    {
      key: "balances",
      size: "wide",
      render: (className) => (
        <ChartCard
          key="balances"
          className={className}
          icon={ChartBarSquareIcon}
          title={m.dashboard_balance_by_institution()}
          money={balance}
        >
          <p className="mb-3 text-sm text-muted-foreground">
            {m.dashboard_balance_illustration({ month: monthYearName(o.month) })}
            {o.snapshotOn && <> {m.dashboard_balance_snapshot_end()}</>}
          </p>
          <ChipLegend
            className="mb-3"
            items={savings.map((i) => ({
              label: i.name,
              tone: toneOfLevel(i.level),
              value: formatRupiahCompact(i.balance),
            }))}
          />
          <StackColumns
            data={o.monthly}
            series={series}
            format={formatRupiah}
            yFormat={formatCompact}
            height={250}
            legend={false}
          />
        </ChartCard>
      ),
    },
    {
      key: "share",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="share"
          className={className}
          icon={ChartPieIcon}
          title={m.dashboard_share_by_institution()}
          word={m.dashboard_institutions({ count: savings.length })}
        >
          <SegmentRing
            data={savings.map((i) => ({
              name: i.name,
              value: i.balance,
              tone: toneOfLevel(i.level),
            }))}
            format={formatRupiah}
            height={230}
            center={{ label: m.dashboard_total(), value: formatRupiahCompact(balance) }}
          />
          <ChipLegend
            className="mt-4"
            items={savings.map((i) => ({
              label: i.name,
              tone: toneOfLevel(i.level),
              value: `${t.share(i.balance)}%`,
            }))}
          />
        </ChartCard>
      ),
    },
  ];
}

function institutionCards(o: FoundationOverview, t: Totals): BentoItem[] {
  const { reportCards } = t;
  const term = o.reportCardTerm;
  const reportCardPeriod = term
    ? term.semester === 1
      ? m.dashboard_report_card_odd_term({ year: term.schoolYear })
      : m.dashboard_report_card_even_term({ year: term.schoolYear })
    : undefined;
  const cards: BentoItem[] = [
    {
      key: "institutions",
      size: "wide",
      render: (className) => (
        <ChartCard
          key="institutions"
          className={className}
          icon={BuildingOffice2Icon}
          title={m.dashboard_institutions_title()}
          all={INSTITUTIONS_ROUTE}
        >
          {o.institutions.map((i) => (
            <ArrowRow
              key={i.id}
              route={INSTITUTIONS_ROUTE}
              lead={{ org: i.name }}
              eyebrow={
                i.attendance === null
                  ? `${m.dashboard_students()}: ${formatNumber(i.students)}`
                  : m.dashboard_institution_pulse({
                      students: formatNumber(i.students),
                      attendance: formatPct(i.attendance),
                    })
              }
              title={i.name}
              status={
                i.balance === null
                  ? undefined
                  : i.closedAt === null
                    ? { label: m.dashboard_cash_open(), tone: "warning" }
                    : { label: m.dashboard_closed_at({ time: i.closedAt }), tone: "success" }
              }
              valueLabel={i.billingPaid === null ? undefined : m.dashboard_billing_paid()}
              value={i.billingPaid === null ? undefined : formatPct(i.billingPaid)}
            />
          ))}
        </ChartCard>
      ),
    },
  ];
  if (reportCards.length)
    cards.push({
      key: "report-cards",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="report-cards"
          className={className}
          icon={ChartBarSquareIcon}
          title={m.dashboard_report_cards_ready()}
          word={reportCardPeriod}
        >
          <MeterList
            rows={reportCards.map((i) => ({
              label: i.name,
              value: pct(i.reportCards.ready, i.reportCards.classes),
              reading: m.dashboard_x_of_y_rombels({
                done: i.reportCards.ready,
                total: i.reportCards.classes,
              }),
            }))}
          />
        </ChartCard>
      ),
    });
  return cards;
}

function peopleCards(o: FoundationOverview, t: Totals): BentoItem[] {
  const certified = pct(o.certifiedTeachers.certified, o.certifiedTeachers.total);
  const { overdue60 } = t;
  const cards: BentoItem[] = [
    {
      key: "students-by-level",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="students-by-level"
          className={className}
          icon={UserGroupIcon}
          title={m.dashboard_students_by_level()}
          figure={formatNumber(t.students)}
        >
          <MeterList
            rows={studentsByLevel(o.institutions).map(([level, students]) => ({
              label: level,
              value: pct(students, t.students),
              reading: formatNumber(students),
            }))}
          />
        </ChartCard>
      ),
    },
    {
      key: "certified-teachers",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="certified-teachers"
          className={className}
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
      ),
    },
  ];
  if (overdue60 !== null)
    cards.push({
      key: "overdue",
      size: "narrow",
      render: (className) => (
        <ChartCard
          key="overdue"
          className={className}
          icon={BanknotesIcon}
          title={m.dashboard_receivables_60()}
          money={overdue60}
        >
          <MeterList
            rows={t.overdue
              .toSorted((a, b) => b.overdue60 - a.overdue60)
              .map((i, n) => ({
                label: i.name,
                value: pct(i.overdue60, overdue60),
                reading: formatRupiahCompact(i.overdue60),
                tone: n === 0 ? "warning" : undefined,
              }))}
          />
        </ChartCard>
      ),
    });
  return cards;
}

export function FoundationDashboard({ overview }: { overview: FoundationOverview }) {
  const totals = foundationTotals(overview);
  return (
    <>
      {overview.snapshotOn && (
        <Block className="text-sm text-muted-foreground">
          <time dateTime={overview.snapshotOn}>
            {m.dashboard_snapshot_as_of({
              date: formatDate(new Date(overview.snapshotOn), { month: "short" }),
            })}
          </time>
        </Block>
      )}
      <FoundationStats overview={overview} totals={totals} />
      <Bento items={balanceCards(overview, totals)} />
      <Bento items={institutionCards(overview, totals)} />
      <Bento items={peopleCards(overview, totals)} />
    </>
  );
}

/** Pupils per level, with institutions of the same level added together, in the order they first appear. */
function studentsByLevel(institutions: readonly { level: string; students: number }[]) {
  const total = new Map<string, number>();
  for (const i of institutions) total.set(i.level, (total.get(i.level) ?? 0) + i.students);
  return [...total];
}
