import { m } from "@cendekia/i18n/messages";
import { ListError } from "@cendekia/ui/components/list-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { createFileRoute } from "@tanstack/react-router";

import { apiRepositories } from "~/api/repositories";
import { FoundationHome, SchoolHome } from "~/features/dashboards";
import { LedgerStatus } from "~/features/reports";
import { useHomeContext, useScopeUnit } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

import { LiveFoundationHome, LiveSchoolHome } from "./-live-home";

export const Route = createFileRoute("/")({
  component: Home,
});

/** Ringkasan: the foundation's overview at the foundation tier, the school's for those who lead a unit. */
function Home() {
  const live = useRepositories() === apiRepositories;
  const unit = useScopeUnit();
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
  if (live && home?.foundationTier) return <LiveFoundationHome person={home.person} />;
  if (live && unit) return <LiveSchoolHome unit={unit} home={home} />;
  const canReadLedger = !!home?.canReadLedger;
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
