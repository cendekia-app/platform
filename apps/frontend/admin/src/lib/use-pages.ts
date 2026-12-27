import { useInfiniteQuery } from "@tanstack/react-query";

import type { Page } from "./console-api";

/** A list read page by page; its rows run together and `more` loads the next page when there is one. */
export function usePages<T>(key: readonly unknown[], load: (cursor?: string) => Promise<Page<T>>) {
  const query = useInfiniteQuery({
    queryKey: key,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => load(pageParam),
    getNextPageParam: (last) => last.nextCursor,
  });
  return {
    items: query.data?.pages.flatMap((page) => page.items) ?? [],
    loading: query.isPending,
    error: query.error,
    retry: () => void query.refetch(),
    more: query.hasNextPage ? () => void query.fetchNextPage() : undefined,
    loadingMore: query.isFetchingNextPage,
  };
}
export type Pages<T> = ReturnType<typeof usePages<T>>;
