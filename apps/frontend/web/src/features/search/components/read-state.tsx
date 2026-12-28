import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";

import { errorMessage, refusalOf } from "~/api/errors";
import { NotFoundScreen } from "~/components/states/not-found-screen";

export function LoadingRecords() {
  return (
    <SkeletonGroup>
      <Skeleton className="h-24" />
      <Skeleton className="h-48" />
    </SkeletonGroup>
  );
}

export function ReadError({ error, refetch }: { error: Error; refetch: () => Promise<unknown> }) {
  return refusalOf(error) === "crash" ? (
    <ErrorState title={errorMessage(error)} onRetry={() => void refetch()} />
  ) : (
    <NotFoundScreen />
  );
}
