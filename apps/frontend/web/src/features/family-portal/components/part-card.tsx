import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";

import type { Part } from "../model/part";

type PartQuery<T> = {
  data: Part<T> | undefined;
  error: unknown;
  isError: boolean;
  isFetchNextPageError?: boolean;
  refetch: () => unknown;
};

/** One part of what a guardian sees of a child. It loads, fails and says it is unused on its own (0036 FR-013). */
export function PartCard<T extends object>({
  title,
  icon,
  query,
  children,
}: {
  title: string;
  icon: ReactNode;
  query: PartQuery<T>;
  children: (data: T) => ReactNode;
}) {
  return (
    <Card aria-label={title}>
      <CardHeader title={title} icon={icon} />
      <CardBody>
        <PartContent query={query}>{children}</PartContent>
      </CardBody>
    </Card>
  );
}

function PartContent<T extends object>({
  query,
  children,
}: {
  query: PartQuery<T>;
  children: (data: T) => ReactNode;
}) {
  const { data } = query;
  // A refusal hides what was loaded before it; a later page that fails leaves the earlier ones.
  if (query.isError && !query.isFetchNextPageError)
    return <ErrorState title={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  if (!data)
    return (
      <SkeletonGroup className="flex flex-col gap-3">
        <Skeleton className="h-10 w-1/2" />
        <Skeleton className="h-11" />
        <Skeleton className="h-11" />
      </SkeletonGroup>
    );
  if ("absent" in data) return <PartNote>{data.absent}</PartNote>;
  return children(data);
}

export const PartNote = ({ children }: { children: ReactNode }) => (
  <p className="text-sm text-muted-foreground">{children}</p>
);
