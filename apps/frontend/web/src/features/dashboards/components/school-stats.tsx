import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Block } from "@cendekia/ui/components/page";
import { cn } from "@cendekia/ui/lib/utils";
import {
  BanknotesIcon,
  DocumentTextIcon,
  FingerPrintIcon,
  IdentificationIcon,
  UserPlusIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import { Fragment, type ReactNode } from "react";

import { StatCard } from "~/components/dashboard/stat-card";

import type { SchoolOverview } from "../model/dashboard-repository";
import { formatPct, monthName, pct, shortDate } from "../model/overview-figures";
import { type IsOn, SCHOOL_BLOCKS, type StatBlock, shownStats } from "../model/school-blocks";

/** One KPI card per block, each built from its own module's figures. */
const CARDS: Record<StatBlock, (o: SchoolOverview) => ReactNode> = {
  attendance: ({ attendance: a }) =>
    a && (
      <StatCard
        icon={FingerPrintIcon}
        title={m.dashboard_attendance()}
        value={formatPct(pct(a.today.present, a.today.total))}
        of={m.dashboard_today()}
        facts={[
          { label: m.dashboard_sick_permit(), value: formatNumber(a.today.sick + a.today.permit) },
          { label: m.dashboard_unexcused(), value: a.today.absent },
        ]}
        route={SCHOOL_BLOCKS.attendance.route}
      />
    ),
  billing: (o) => (
    <StatCard
      icon={BanknotesIcon}
      title={m.dashboard_billing_paid()}
      value={formatPct(pct(o.billing.paid, o.billing.billed))}
      of={monthName(o.month)}
      change={o.billing.change}
      facts={[
        {
          label: m.dashboard_paid_off(),
          value: m.dashboard_pupils({ count: o.billing.paidCount }),
        },
        { label: m.dashboard_overdue_60(), money: o.billing.overdue60 },
      ]}
      route={SCHOOL_BLOCKS.billing.route}
    />
  ),
  reportCards: ({ reportCards: r }) => (
    <StatCard
      icon={DocumentTextIcon}
      title={m.dashboard_report_cards_ready()}
      value={formatNumber(r.ready)}
      of={m.dashboard_of_rombels({ count: r.classes })}
      meter={r.classes ? (r.ready / r.classes) * 100 : 0}
      note={m.dashboard_publish_on({ date: shortDate(r.publish) })}
      route={SCHOOL_BLOCKS.reportCards.route}
    />
  ),
  staff: ({ staff: s }) => (
    <StatCard
      icon={IdentificationIcon}
      title={m.dashboard_staff_present()}
      value={formatNumber(s.present)}
      of={m.dashboard_of({ count: s.total })}
      facts={[
        { label: m.dashboard_leave(), value: s.leave },
        { label: m.dashboard_duty(), value: s.duty },
      ]}
      route={SCHOOL_BLOCKS.staff.route}
    />
  ),
  admissions: ({ admissions: a }) => (
    <StatCard
      icon={UserPlusIcon}
      title={m.dashboard_applicants()}
      value={formatNumber(a.applicants)}
      of={m.dashboard_quota({ count: a.quota })}
      change={a.change}
      facts={[
        { label: m.dashboard_verified(), value: a.verified },
        { label: m.dashboard_closes(), value: shortDate(a.closes) },
      ]}
      route={SCHOOL_BLOCKS.admissions.route}
    />
  ),
  savings: ({ savings: s }) => (
    <StatCard
      icon={WalletIcon}
      title={m.dashboard_savings_held()}
      money={s.balance}
      change={s.change}
      facts={[
        { label: m.dashboard_saving(), value: formatPct(s.participation) },
        { label: m.dashboard_difference(), money: s.difference },
      ]}
      route={SCHOOL_BLOCKS.savings.route}
    />
  ),
};

/** Columns per visible card count, so the row closes the gap a missing module leaves; an odd third card on a phone
 * takes the whole second row. */
const COLUMNS: Record<number, string> = {
  1: "grid-cols-1",
  2: "grid-cols-2",
  3: "grid-cols-2 *:last:col-span-2 @5xl:grid-cols-3 @5xl:*:last:col-span-1",
  4: "grid-cols-2 @5xl:grid-cols-4",
};

/** The principal's KPI row: up to four cards from the modules the school has bought. */
export function SchoolStats({ overview, isOn }: { overview: SchoolOverview; isOn: IsOn }) {
  const shown = shownStats(
    (ref) =>
      isOn(ref) && (ref.module !== SCHOOL_BLOCKS.attendance.module || overview.attendance !== null),
  );
  if (shown.length === 0) return null;
  return (
    <Block className={cn("grid gap-3", COLUMNS[shown.length])}>
      {shown.map((b) => (
        <Fragment key={b}>{CARDS[b](overview)}</Fragment>
      ))}
    </Block>
  );
}
