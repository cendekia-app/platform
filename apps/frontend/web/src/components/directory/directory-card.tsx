import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CaretLeftIcon, CaretRightIcon } from "@phosphor-icons/react";
import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

import type { PrivateList } from "./use-private-list";

/** The skeleton, the refusal or the result of a list. */
export function ListState<T>({
  query,
  explain,
  empty,
  children,
}: {
  /** One query, or several read as one. */
  query: Pick<UseQueryResult<T>, "isError" | "error" | "data"> & { refetch: () => unknown };
  explain?: (error: unknown) => string;
  /** Shown in place of the rows; nothing or false when there are rows. */
  empty?: ReactNode;
  children: (data: T) => ReactNode;
}) {
  if (query.isError)
    return <ErrorState title={explain?.(query.error)} onRetry={() => void query.refetch()} />;
  if (query.data === undefined)
    return (
      <SkeletonGroup className="flex flex-col gap-3 p-4">
        <Skeleton className="h-12" />
        <Skeleton className="h-12" />
        <Skeleton className="h-12" />
        <Skeleton className="h-12" />
      </SkeletonGroup>
    );
  return empty || children(query.data);
}

/** "Sebelumnya" and "Berikutnya" at the foot of a list card; nothing when the list fits on one page. */
export function Pager({ previous, next }: { previous?: () => void; next?: () => void }) {
  if (!previous && !next) return null;
  return (
    <CardFooter className="mt-auto justify-between">
      <Button disabled={!previous} onClick={previous}>
        <CaretLeftIcon aria-hidden />
        {m.pupil_prev()}
      </Button>
      <Button disabled={!next} onClick={next}>
        {m.pupil_next()}
        <CaretRightIcon aria-hidden />
      </Button>
    </CardFooter>
  );
}

type PageOf<T> = { items: readonly T[]; nextCursor?: string };

/**
 * A searchable list of people in one card: search and filters on top, rows, then the pager at the foot.
 */
export function DirectoryCard<T>({
  list,
  query,
  placeholder,
  filters,
  explain,
  empty,
  children,
}: {
  list: PrivateList;
  query: UseQueryResult<PageOf<T>>;
  /** What the search looks in, such as "Nama, NIS, atau NISN". */
  placeholder: string;
  filters?: ReactNode;
  explain?: (error: unknown) => string;
  empty: { title: string; description?: string; action?: ReactNode };
  children: (items: readonly T[]) => ReactNode;
}) {
  const next = query.data?.nextCursor;
  return (
    <Card>
      <form
        method="post"
        autoComplete="off"
        className="border-b"
        onSubmit={(event) => {
          event.preventDefault();
          list.submit();
        }}
      >
        <Toolbar
          inset
          search={list.text}
          onSearch={list.type}
          placeholder={placeholder}
          filters={filters}
        />
        <output className="block px-4 pb-3 text-sm text-muted-foreground empty:hidden">
          {list.tooShort && m.enrol_short()}
        </output>
      </form>
      <ListState
        query={query}
        explain={explain}
        empty={
          query.data?.items.length === 0 ? (
            <EmptyState title={empty.title} description={empty.description} action={empty.action} />
          ) : undefined
        }
      >
        {(page) => children(page.items)}
      </ListState>
      <Pager previous={list.previous} next={next ? () => list.next(next) : undefined} />
    </Card>
  );
}
