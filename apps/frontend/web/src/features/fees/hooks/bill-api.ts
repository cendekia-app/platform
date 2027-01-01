import { ApiError } from "@cendekia/api-client";
import {
  createCollectionInstruction,
  getChildBills,
  getCollectionInstruction,
  type CollectionRequest,
} from "@cendekia/api-client/finance";
import { GetChildBillsResponse } from "@cendekia/contracts/finance";
import {
  infiniteQueryOptions,
  queryOptions,
  replaceEqualDeep,
  type InfiniteData,
} from "@tanstack/react-query";

const family = (child: string) => ({
  headers: { "X-Child-ID": child },
  cache: "no-store" as const,
});
const key = (child: string) => ["family-portal", "child", child, "fees"] as const;
const denied = { pages: [null], pageParams: [""] };

export function billsQuery(child: string) {
  return infiniteQueryOptions({
    queryKey: key(child),
    initialPageParam: "",
    queryFn: async ({ pageParam, signal, client }) => {
      try {
        const result = await getChildBills(
          { cursor: pageParam || undefined },
          { ...family(child), signal },
        );
        if (result.status !== 200) throw new Error("getChildBills");
        return GetChildBillsResponse.parse(result.data);
      } catch (error) {
        if (error instanceof ApiError && !signal.aborted) {
          if (error.status === 403 || error.status === 404) return null;
          if (error.status === 401 && client.getQueryData(key(child))) {
            client.setQueryData(key(child), denied);
          }
        }
        throw error;
      }
    },
    structuralSharing: (previous, next) =>
      (next as InfiniteData<unknown>).pages.includes(null)
        ? denied
        : replaceEqualDeep(previous, next),
    getNextPageParam: (page) => page?.nextCursor,
    gcTime: 0,
  });
}
export function instructionQuery(child: string, id: string) {
  return queryOptions({
    queryKey: [...key(child), "instruction", id],
    queryFn: async () => {
      const result = await getCollectionInstruction(id, family(child));
      if (result.status !== 200) throw new Error("getCollectionInstruction");
      return result.data;
    },
    gcTime: 0,
    retry: false,
    networkMode: "always",
  });
}
export async function requestInstruction(child: string, retry: string, request: CollectionRequest) {
  const scope = family(child);
  const result = await createCollectionInstruction(request, {
    ...scope,
    headers: { ...scope.headers, "Idempotency-Key": retry },
  });
  if (result.status !== 201) throw new Error("createCollectionInstruction");
  return result.data;
}
