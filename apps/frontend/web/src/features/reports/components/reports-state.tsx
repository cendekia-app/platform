import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { DocumentChartBarIcon } from "@heroicons/react/24/outline";
import type { UseQueryResult } from "@tanstack/react-query";

const EMPTY_ICON = <DocumentChartBarIcon />;

export function ReportsState({
  title,
  unavailableTitle,
  unavailableDescription,
  query,
}: {
  title: string;
  unavailableTitle: string;
  unavailableDescription: string;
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
            icon={EMPTY_ICON}
            title={unavailableTitle}
            description={unavailableDescription}
          />
        )}
      </Block>
    </Page>
  );
}
