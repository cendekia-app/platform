import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { LockClosedIcon } from "@heroicons/react/24/outline";
import type { UseQueryResult } from "@tanstack/react-query";

const LOCK_ICON = <LockClosedIcon />;

export function CashClosingState({
  title,
  query,
}: {
  title: string;
  query: Pick<UseQueryResult, "isPending" | "isError" | "refetch">;
}) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        {query.isPending ? (
          <Skeleton className="h-64 rounded-xl" />
        ) : query.isError ? (
          <ErrorState onRetry={() => void query.refetch()} />
        ) : (
          <EmptyState
            icon={LOCK_ICON}
            title={m.closing_unavailable()}
            description={m.closing_unavailable_hint()}
          />
        )}
      </Block>
    </Page>
  );
}
