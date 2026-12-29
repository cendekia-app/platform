import type { UnitPulse, UnitsOverview } from "@cendekia/api-client/consolidation";
import { formatShortDate, formatNumber, formatRupiahCompact } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page } from "@cendekia/ui/components/page";
import { cn } from "@cendekia/ui/lib/utils";
import {
  BanknotesIcon,
  CheckCircleIcon,
  UserGroupIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ChartCard } from "~/components/dashboard/chart-card";
import { MeterList } from "~/components/dashboard/meter-list";
import { StatCard } from "~/components/dashboard/stat-card";
import { ListState } from "~/components/directory/directory-card";

import { useOverview } from "../hooks/use-overview";
import { leftOpen, schoolsOf, shareText, totalsOf } from "../model/view";
import { SchoolsTable } from "./schools-table";

/**
 * The board's home: what needs a look today, what the foundation holds and is owed, then the schools side by side
 * (spec 0054, UX-001). Without a school in the view it leaves the page to `fallback`.
 */
export function FoundationToday({
  foundation,
  header,
  fallback,
  onOpen,
}: {
  foundation: string;
  header: ReactNode;
  fallback: ReactNode;
  onOpen: (unit: string) => void;
}) {
  const query = useOverview(foundation);
  if (query.data?.units.length === 0) return fallback;
  return (
    <Page>
      {header}
      <ListState query={query} explain={errorMessage}>
        {(overview) => (
          <>
            <LeftOpen overview={overview} />
            <Figures overview={overview} />
            <Block>
              <Card>
                <CardHeader title={m.foundation_schools()} />
                <SchoolsTable units={overview.units} onOpen={onOpen} />
              </Card>
            </Block>
            <Compared units={schoolsOf(overview.units)} />
          </>
        )}
      </ListState>
    </Page>
  );
}

function LeftOpen({ overview }: { overview: UnitsOverview }) {
  const open = leftOpen(overview);
  const [first] = open;
  if (!first) return null;
  const day = formatShortDate(first.since);
  return (
    <Block>
      {open.length === 1 ? (
        <Notice tone="warning" title={m.foundation_open_one({ name: first.name, day })} />
      ) : (
        <Notice tone="warning" title={m.foundation_open_many({ count: open.length })}>
          {open
            .map(({ name, since }) => m.foundation_open_item({ name, day: formatShortDate(since) }))
            .join(", ")}
        </Notice>
      )}
    </Block>
  );
}

const columns = ["", "@md:grid-cols-1", "@md:grid-cols-2", "@md:grid-cols-3", "@md:grid-cols-2"];

function Figures({ overview }: { overview: UnitsOverview }) {
  const totals = totalsOf(overview);
  const cards = [
    <StatCard
      key="pupils"
      icon={UserGroupIcon}
      title={m.dashboard_students()}
      value={formatNumber(totals.pupils)}
      facts={[
        { label: m.foundation_staff(), value: formatNumber(totals.staff) },
        { label: m.foundation_schools(), value: schoolsOf(overview.units).length },
      ]}
    />,
  ];
  if (totals.counted && totals.present !== undefined && totals.registerDay)
    cards.push(
      <StatCard
        key="attendance"
        icon={CheckCircleIcon}
        title={m.foundation_attendance()}
        value={shareText(totals.present, totals.counted)}
        facts={[
          {
            label: m.foundation_attendance_on({ day: formatShortDate(totals.registerDay) }),
            value: m.dashboard_x_of_y({
              done: formatNumber(totals.present),
              total: formatNumber(totals.counted),
            }),
          },
        ]}
      />,
    );
  if (totals.savings !== undefined)
    cards.push(
      <StatCard
        key="savings"
        icon={WalletIcon}
        title={m.foundation_savings()}
        money={totals.savings}
        facts={overview.units
          .filter((unit) => unit.savings)
          .toSorted((a, b) => (b.savings ?? 0) - (a.savings ?? 0))
          .slice(0, 2)
          .map((unit) => ({ label: unit.name, money: unit.savings ?? 0 }))}
      />,
    );
  if (totals.received !== undefined)
    cards.push(
      <StatCard
        key="fees"
        icon={BanknotesIcon}
        title={m.foundation_received()}
        money={totals.received}
        facts={[
          { label: m.foundation_billed(), money: totals.billed ?? 0 },
          { label: m.foundation_unpaid(), money: totals.unpaid ?? 0 },
        ]}
      />,
    );
  return (
    <Block
      className={cn("grid gap-3", columns[cards.length], cards.length === 4 && "@5xl:grid-cols-4")}
    >
      {cards}
    </Block>
  );
}

/** Bars against the largest school. One school alone has nothing to compare with. */
function Compared({ units }: { units: readonly UnitPulse[] }) {
  if (units.length < 2) return null;
  const bars = (read: (unit: UnitPulse) => number | undefined, text: (value: number) => string) => {
    const known = units
      .flatMap((unit) => {
        const value = read(unit);
        return value === undefined ? [] : [{ label: unit.name, value }];
      })
      .toSorted((a, b) => b.value - a.value);
    const largest = known[0]?.value || 1;
    return known.map(({ label, value }) => ({
      label,
      value: Math.max(0, (value / largest) * 100),
      reading: text(value),
    }));
  };
  const unpaid = bars((unit) => unit.fees?.unpaid, formatRupiahCompact);
  return (
    <Block className="grid gap-3 @3xl:grid-cols-2">
      <ChartCard title={m.foundation_pupils_by_school()}>
        <MeterList rows={bars((unit) => unit.pupils, formatNumber)} />
      </ChartCard>
      {unpaid.length > 1 && (
        <ChartCard title={m.foundation_unpaid_by_school()}>
          <MeterList rows={unpaid} />
        </ChartCard>
      )}
    </Block>
  );
}
