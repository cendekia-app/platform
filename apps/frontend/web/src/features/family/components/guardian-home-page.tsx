import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CalendarDaysIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";

import { ChartCard } from "~/components/dashboard/chart-card";
import { Bento } from "~/components/page/bento";

import { demoFamilyData } from "../hooks/demo-family";
import type { ChildCharge } from "../model/family-repository";
import {
  AttendanceCard,
  BillsCard,
  buildFamilyStats,
  portalVisibility,
  visibleCards,
  type IsOn,
  CanteenCard,
  ExamsCard,
  GradesCard,
  NewsCard,
  RecentCard,
  SavingsCard,
} from "./family-home-cards";
import { FamilyLiveGate } from "./family-live-gate";

export function GuardianHomePage({
  unitName,
  isOn,
  onNavigate,
}: {
  unitName?: string | null;
  isOn?: IsOn;
  onNavigate?: (route: string) => void;
}) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_child_school()} />;
  }
  return <GuardianHomeView isOn={isOn} unitName={unitName} onNavigate={onNavigate ?? (() => {})} />;
}

function GuardianHomeView({
  unitName,
  isOn,
  onNavigate,
}: {
  unitName?: string | null;
  isOn?: IsOn;
  onNavigate: (route: string) => void;
}) {
  const { child, charges } = demoFamilyData(unitName);
  const pending = charges.find((charge) => charge.state === "approve");
  const upcoming = charges.filter(
    (charge) => charge.state === "approve" || charge.state === "auto",
  );
  const visible = portalVisibility("guardian", isOn);
  const stats = buildFamilyStats("guardian", child, visible);

  const noticeAction = useMemo(
    () => (
      <Button size="sm" variant="secondary" onClick={() => onNavigate("/family-savings/charges")}>
        {m.family_view()}
      </Button>
    ),
    [onNavigate],
  );

  return (
    <Page>
      <PageHeader title={child.name} meta={[m.family_semester()]} />

      {visible.upcoming && pending && (
        <Block>
          <Notice
            tone="warning"
            title={`${pending.title}, ${formatRupiah(pending.amount)}`}
            action={noticeAction}
          >
            {m.portal_notice({ date: pending.date })}
          </Notice>
        </Block>
      )}

      {stats.length > 0 && (
        <Block className="grid grid-cols-2 gap-3 @5xl:grid-cols-4">{stats}</Block>
      )}

      <Bento
        items={visibleCards(
          [
            { key: "news", size: "wide", render: (c) => <NewsCard key="news" className={c} /> },
            {
              key: "attendance",
              size: "narrow",
              render: (c) => <AttendanceCard key="attendance" className={c} />,
            },
            {
              key: "grades",
              size: "narrow",
              render: (c) => <GradesCard key="grades" className={c} />,
            },
            {
              key: "exams",
              size: "narrow",
              render: (c) => <ExamsCard guardian key="exams" className={c} />,
            },
            {
              key: "canteen",
              size: "narrow",
              render: (c) => (
                <CanteenCard key="canteen" who="guardian" child={child} className={c} />
              ),
            },
            { key: "bills", size: "wide", render: (c) => <BillsCard key="bills" className={c} /> },
            {
              key: "upcoming",
              size: "narrow",
              render: (c) => <UpcomingCard key="upcoming" className={c} upcoming={upcoming} />,
            },
            {
              key: "savings",
              size: "wide",
              render: (c) => <SavingsCard key="savings" child={child} className={c} />,
            },
            {
              key: "recent",
              size: "narrow",
              render: (c) => <RecentCard key="recent" who="guardian" className={c} />,
            },
          ],
          visible,
        )}
      />
    </Page>
  );
}

function UpcomingCard({
  className,
  upcoming,
}: {
  className: string;
  upcoming: readonly ChildCharge[];
}) {
  return (
    <ChartCard
      className={className}
      icon={CalendarDaysIcon}
      title={m.portal_upcoming_deductions()}
      figure={upcoming.length}
      all="/family-savings/charges"
    >
      <DataList
        columns={[
          { label: m.portal_deduction(), main: true },
          { label: "PIN", width: "w-24" },
          { label: m.portal_amount(), width: "w-20", align: "right", strong: true },
        ]}
        rows={upcoming.map((charge) => ({
          key: charge.id,
          cells: [
            <span key="t" className="truncate" title={charge.date}>
              {charge.title}
            </span>,
            charge.state === "approve" ? (
              <Badge key="b" tone="warning">
                {m.portal_waiting()}
              </Badge>
            ) : (
              <Badge key="b" tone="success">
                {m.portal_approved()}
              </Badge>
            ),
            formatRupiah(charge.amount),
          ],
        }))}
      />
    </ChartCard>
  );
}
