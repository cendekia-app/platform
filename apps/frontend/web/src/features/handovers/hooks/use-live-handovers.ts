import {
  correctHandoverDeposit,
  countHandover,
  listHandovers,
  resolveHandover,
  type Handover,
} from "@cendekia/api-client/finance";
import { useInfiniteQuery } from "@tanstack/react-query";

import { useCashWrite } from "~/hooks/use-cash-write";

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

type Change =
  | { countedAmount: number }
  | { note: string }
  | { depositLineId: string; correctAmount: number; reason: string };

export function useHandoverChange(
  unit: string,
  row: Handover,
  onSaved: (row: Handover) => void,
  onHold: (busy: boolean) => void,
) {
  const write = useCashWrite<Handover>(unit, onSaved, onHold);
  return {
    ...write,
    submit: (change: Change) =>
      write.send(async (headers) => {
        const result =
          "note" in change
            ? await resolveHandover(row.id, change, { headers })
            : "depositLineId" in change
              ? await correctHandoverDeposit(row.id, change, { headers })
              : await countHandover(row.id, change, { headers });
        if (result.status !== 200) throw new Error(`Unexpected status: ${result.status}`);
        return result.data;
      }, row.version),
  };
}
