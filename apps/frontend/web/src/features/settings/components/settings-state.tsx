import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";

import type { useNumbering } from "../hooks/use-settings";

export function SettingsState({
  title,
  query,
}: {
  title: string;
  query: ReturnType<typeof useNumbering>["query"];
}) {
  return (
    <Page>
      <PageHeader title={title} />
      {query.isPending ? (
        <Skeleton className="h-64 w-full" />
      ) : query.isError ? (
        <ErrorState onRetry={() => void query.refetch()} />
      ) : (
        <EmptyState title={title} description={m.settings_unavailable()} />
      )}
    </Page>
  );
}
