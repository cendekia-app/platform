import { formatIsoDate } from "@cendekia/i18n";
import { Block, Page } from "@cendekia/ui/components/page";
import { useState } from "react";

import { LatestAnnouncements } from "~/features/announcements";
import { ApprovalsLink, DashboardHeader } from "~/features/dashboards";
import { FoundationToday } from "~/features/foundation";
import { CashStatus, LedgerStatus, LiveReports } from "~/features/reports";
import {
  type useHomeContext,
  useIsOffered,
  useReadPermission,
  useScopeFoundation,
} from "~/features/shell";

import { useOpenSchool } from "./-for-foundation";
import { SchoolActivities, SchoolToday } from "./-school-today";
import { Waiting } from "./-waiting";
import { useApprovalTopics } from "./-waiting-topics";

type Home = ReturnType<typeof useHomeContext>["home"];

/** Ringkasan of the foundation, read from the API. */
export function LiveFoundationHome({ person }: { person: NonNullable<Home>["person"] }) {
  const foundation = useScopeFoundation();
  const openSchool = useOpenSchool();
  // Until a school joins the overview, the board reads the savings report it had before.
  const savings = <LiveReports board canExport={false} />;
  if (!foundation) return savings;
  return (
    <FoundationToday
      foundation={foundation}
      header={<DashboardHeader person={person} />}
      fallback={savings}
      onOpen={openSchool}
    />
  );
}

/** Beranda of a school, read from the API. */
export function LiveSchoolHome({ unit, home }: { unit: string; home: Home }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const offered = useIsOffered("/messaging/announcements");
  const reads = useReadPermission("communication.announcement.read");
  const approvals = useApprovalTopics();
  const reconciliation = useIsOffered("/bookkeeping/reconciliation");
  const canReadLedger = !!home?.canReadLedger;
  return (
    <Page>
      <DashboardHeader person={home?.person ?? null}>
        {home?.leads && home.approvalsRoute && <ApprovalsLink route={home.approvalsRoute} />}
      </DashboardHeader>
      <SchoolToday unit={unit} today={today} />
      <Block className="flex flex-wrap gap-3 *:grow *:basis-84 empty:hidden @5xl:*:basis-3/10">
        <Waiting key={unit} unit={unit} more={approvals} preview />
        <SchoolActivities unit={unit} />
        {offered && reads && <LatestAnnouncements unit={unit} />}
        {canReadLedger && (
          <div className="flex min-w-0 flex-col gap-3 *:first:grow empty:hidden">
            {reconciliation && <CashStatus unit={unit} today={today} />}
            <LedgerStatus allowed={canReadLedger} />
          </div>
        )}
      </Block>
    </Page>
  );
}
