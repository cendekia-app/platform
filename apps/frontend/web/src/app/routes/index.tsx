import { m } from "@cendekia/i18n/messages";
import { ListError } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { createFileRoute } from "@tanstack/react-router";

import { apiRepositories } from "~/api/repositories";
import { LatestAnnouncements } from "~/features/announcements";
import { ApprovalsLink, DashboardHeader, FoundationHome, SchoolHome } from "~/features/dashboards";
import { FoundationToday } from "~/features/foundation";
import { CashStatus, LiveReports, LedgerStatus } from "~/features/reports";
import {
  useHomeContext,
  useIsOffered,
  useReadPermission,
  useScopeFoundation,
  useScopeUnit,
} from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

import { useOpenSchool } from "./-for-foundation";
import { SchoolToday } from "./-school-today";
import { Waiting } from "./-waiting";
import { useApprovalTopics } from "./-waiting-topics";

export const Route = createFileRoute("/")({
  component: Home,
});

/** Ringkasan: the foundation's overview at the foundation tier, the school's for those who lead a unit. */
function Home() {
  const live = useRepositories() === apiRepositories;
  const unit = useScopeUnit();
  const foundation = useScopeFoundation();
  const openSchool = useOpenSchool();
  const offered = useIsOffered("/messaging/announcements");
  const reads = useReadPermission("communication.announcement.read");
  const approvals = useApprovalTopics();
  const { home, loading, failed, retry } = useHomeContext();
  if (failed && !home) return <ListError message={m.error_title()} onRetry={retry} />;
  if (loading) {
    return (
      <SkeletonGroup label={m.home_loading()} className="flex flex-col gap-4">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-44 w-full rounded-xl" />
      </SkeletonGroup>
    );
  }
  if (home?.foundationTier && live) {
    // Until a school joins the overview, the board reads the savings report it had before.
    const savings = <LiveReports board canExport={false} />;
    return foundation ? (
      <FoundationToday
        foundation={foundation}
        header={<DashboardHeader person={home.person} />}
        fallback={savings}
        onOpen={openSchool}
      />
    ) : (
      savings
    );
  }
  const canReadLedger = !!home?.canReadLedger;
  if (live && unit)
    return (
      <Page>
        <DashboardHeader person={home?.person ?? null}>
          {home?.leads && home.approvalsRoute && <ApprovalsLink route={home.approvalsRoute} />}
        </DashboardHeader>
        <Waiting unit={unit} more={approvals} />
        <SchoolToday unit={unit} />
        {offered && reads && <LatestAnnouncements unit={unit} />}
        {home?.leads && canReadLedger && <CashStatus />}
        <LedgerStatus allowed={canReadLedger} />
      </Page>
    );
  if (!home?.leads)
    return (
      <Page>
        <PageHeader title={m.home_title()}>
          <p className="text-sm text-muted-foreground">{m.home_description()}</p>
        </PageHeader>
        <LedgerStatus allowed={canReadLedger} />
      </Page>
    );
  if (home.foundationTier) return <FoundationHome person={home.person} />;
  return (
    <SchoolHome person={home.person} isOn={home.isOn} approvalsRoute={home.approvalsRoute}>
      {canReadLedger && (
        <Block className="grid gap-3">
          <LedgerStatus allowed />
        </Block>
      )}
    </SchoolHome>
  );
}
