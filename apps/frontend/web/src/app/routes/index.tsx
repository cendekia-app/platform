import { m } from "@cendekia/i18n/messages";
import { ListError } from "@cendekia/ui/components/list-state";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { createFileRoute } from "@tanstack/react-router";

import { apiRepositories } from "~/api/repositories";
import { FoundationHome, SchoolHome } from "~/features/dashboards";
import { CashStatus, LiveReports, LedgerStatus } from "~/features/reports";
import { useHomeContext } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/")({
  component: Home,
});

function Welcome() {
  return (
    <header>
      <h1 className="text-xl font-semibold">{m.home_title()}</h1>
      <p className="text-sm text-muted-foreground">{m.home_description()}</p>
    </header>
  );
}

/** Ringkasan: the foundation's overview at the foundation tier, the school's for those who lead a unit. */
function Home() {
  const live = useRepositories() === apiRepositories;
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
  if (home?.foundationTier && live) return <LiveReports board canExport={false} />;
  if (!home?.leads)
    return (
      <>
        <Welcome />
        <LedgerStatus allowed={!!home?.canReadLedger} />
      </>
    );
  if (home.foundationTier) return <FoundationHome person={home.person} />;
  return (
    <SchoolHome person={home.person} isOn={home.isOn} approvalsRoute={home.approvalsRoute}>
      {home.canReadLedger && (
        <Block className="grid gap-3">
          {live && <CashStatus />}
          <LedgerStatus allowed />
        </Block>
      )}
    </SchoolHome>
  );
}
