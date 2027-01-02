import { Page } from "@cendekia/ui/components/page";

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
import { SchoolToday } from "./-school-today";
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

/** Beranda of a school, read from the API: what waits for this person, then the school today. */
export function LiveSchoolHome({ unit, home }: { unit: string; home: Home }) {
  const offered = useIsOffered("/messaging/announcements");
  const reads = useReadPermission("communication.announcement.read");
  const approvals = useApprovalTopics();
  const canReadLedger = !!home?.canReadLedger;
  return (
    <Page>
      <DashboardHeader person={home?.person ?? null}>
        {home?.leads && home.approvalsRoute && <ApprovalsLink route={home.approvalsRoute} />}
      </DashboardHeader>
      <Waiting key={unit} unit={unit} more={approvals} preview />
      <SchoolToday unit={unit} />
      {offered && reads && <LatestAnnouncements unit={unit} />}
      {home?.leads && canReadLedger && <CashStatus />}
      <LedgerStatus allowed={canReadLedger} />
    </Page>
  );
}
