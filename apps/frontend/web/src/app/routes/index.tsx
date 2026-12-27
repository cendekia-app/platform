import { m } from "@cendekia/i18n/messages";
import { ListError } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { createFileRoute } from "@tanstack/react-router";
import type { ComponentProps } from "react";

import { apiRepositories } from "~/api/repositories";
import { LatestAnnouncements } from "~/features/announcements";
import { DashboardHeader, FoundationHome, SchoolHome } from "~/features/dashboards";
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
import { Waiting } from "./-waiting";
import { useApprovalTopics } from "./-waiting-topics";

export const Route = createFileRoute("/")({
  component: Home,
});

function News({ unit }: { unit: string }) {
  const offered = useIsOffered("/messaging/announcements");
  const reads = useReadPermission("communication.announcement.read");
  return offered && reads && <LatestAnnouncements unit={unit} />;
}

/** The schools side by side. Until one joins the overview, the board reads the savings report it had before. */
function Board({ person }: ComponentProps<typeof DashboardHeader>) {
  const foundation = useScopeFoundation();
  const openSchool = useOpenSchool();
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

/** Ringkasan: the foundation's overview at the foundation tier, the school's for those who lead a unit. */
function Home() {
  const live = useRepositories() === apiRepositories;
  const unit = useScopeUnit();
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
  const today = live && unit && (
    <>
      <Waiting unit={unit} more={approvals} />
      <News unit={unit} />
    </>
  );
  if (home?.foundationTier && live) return <Board person={home.person} />;
  if (!home?.leads)
    return (
      <Page>
        <PageHeader title={m.home_title()}>
          <p className="text-sm text-muted-foreground">{m.home_description()}</p>
        </PageHeader>
        {today}
        <LedgerStatus allowed={!!home?.canReadLedger} />
      </Page>
    );
  if (home.foundationTier) return <FoundationHome person={home.person} />;
  return (
    <SchoolHome person={home.person} isOn={home.isOn} approvalsRoute={home.approvalsRoute}>
      {today}
      {home.canReadLedger && (
        <Block className="grid gap-3">
          {live && <CashStatus />}
          <LedgerStatus allowed />
        </Block>
      )}
    </SchoolHome>
  );
}
