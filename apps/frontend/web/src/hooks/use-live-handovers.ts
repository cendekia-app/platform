import { listHandovers } from "@cendekia/api-client/finance";
import { useInfiniteQuery } from "@tanstack/react-query";

export function useLiveHandovers(unit: string) {
  return useInfiniteQuery({
    queryKey: ["cash", unit, "handovers"],
    refetchInterval: 30000,
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      const response = await listHandovers(
        { status: ["open", "disputed"], ...(pageParam && { cursor: pageParam }) },
        { headers: { "X-Unit-ID": unit } },
      );
      if (response.status !== 200) throw new Error(`Unexpected status: ${response.status}`);
      return response.data;
    },
    getNextPageParam: (page) => page.nextCursor,
  });
}

/** The first page of handovers nobody has counted yet. */
export async function openHandovers(unit: string) {
  const response = await listHandovers({ status: ["open"] }, { headers: { "X-Unit-ID": unit } });
  if (response.status !== 200) throw new Error(`Unexpected status: ${response.status}`);
  return response.data;
}
