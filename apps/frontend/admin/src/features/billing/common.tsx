import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ReadState } from "@cendekia/ui/components/credit-wallet";
import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { consoleError } from "../activation/hooks/console-api";

export function field(data: FormData, name: string) {
  const v = data.get(name);
  return typeof v === "string" ? v.trim() : "";
}
export function integer(data: FormData, name: string) {
  const raw = field(data, name);
  if (!/^-?\d{1,16}$/.test(raw)) return Number.NaN;
  const value = Number(BigInt(raw));
  return Number.isSafeInteger(value) ? value : Number.NaN;
}
export function useDecision() {
  const client = useQueryClient();
  return {
    refresh: () => client.invalidateQueries({ queryKey: ["billing"] }),
    refusal: (error: unknown) => {
      if (
        error instanceof ApiError &&
        error.status >= 400 &&
        error.status < 500 &&
        error.status !== 408
      ) {
        return error.status === 412 ? m.prepaid_refused() : error.title || m.prepaid_refused();
      }
      return undefined;
    },
  };
}

export function BillingPage({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="mx-auto grid max-w-6xl gap-5 p-4 wrap-anywhere sm:p-6 lg:p-8">
      <nav className="flex flex-wrap gap-4 text-sm text-primary underline">
        <a href="/">{m.console_title()}</a>
        <a href="/credits">{m.prepaid_credits()}</a>
        <a href="/plans">{m.prepaid_plans()}</a>
      </nav>
      <h1 className="text-2xl font-semibold">{title}</h1>
      {children}
    </main>
  );
}
type Page<T> = { items: T[]; nextCursor?: string };
export function Records<T>({
  scope,
  load,
  children,
}: {
  scope: string;
  load: (cursor?: string) => Promise<Page<T>>;
  children: (items: T[]) => ReactNode;
}) {
  const query = useInfiniteQuery({
    queryKey: ["billing", scope],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => load(pageParam),
    getNextPageParam: (last) => last.nextCursor,
  });
  if (!query.isSuccess)
    return (
      <ReadState failed={query.isError} retry={() => void query.refetch()}>
        {consoleError(query.error)}
      </ReadState>
    );
  const items = query.data.pages.flatMap((p) => p.items);
  return (
    <>
      {items.length ? children(items) : <p>{m.prepaid_empty()}</p>}
      {query.hasNextPage && (
        <Button loading={query.isFetching} onClick={() => void query.fetchNextPage()}>
          {m.prepaid_more()}
        </Button>
      )}
    </>
  );
}
