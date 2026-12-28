import { ApiError } from "@cendekia/api-client";
import {
  createCollectionInstruction,
  getChildBills,
  getCollectionInstruction,
  type CollectionRequest,
} from "@cendekia/api-client/finance";
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";

const family = (child: string) => ({
  headers: { "X-Child-ID": child },
  cache: "no-store" as const,
});
const key = (child: string) => ["family-portal", "child", child, "fees"] as const;

export function billsQuery(child: string) {
  return infiniteQueryOptions({
    queryKey: key(child),
    initialPageParam: "",
    queryFn: async ({ pageParam }) => {
      try {
        const result = await getChildBills({ cursor: pageParam || undefined }, family(child));
        if (result.status !== 200) throw new Error("getChildBills");
        return result.data;
      } catch (error) {
        if (error instanceof ApiError && error.status === 403) return null;
        throw error;
      }
    },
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
