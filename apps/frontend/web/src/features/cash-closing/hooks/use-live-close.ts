import {
  createDayClose,
  listDayCloses,
  lockDayClose,
  recountDayClose,
  type DayClose,
  type DayCloseStreamCount,
  type DenominationCount,
} from "@cendekia/api-client/finance";
import { listPolicies } from "@cendekia/api-client/setting";
import { useQuery } from "@tanstack/react-query";

import { useCashWrite } from "~/hooks/use-cash-write";

import { orderedDenominations } from "../model/live-count";

const key = "finance.cash_denominations";
export function useLiveClose(unit: string, date: string, canCount: boolean) {
  const headers = { "X-Unit-ID": unit };
  const close = useQuery({
    queryKey: ["cash", unit, "close", date],
    refetchInterval: 30000,
    retry: false,
    queryFn: async () => {
      const res = await listDayCloses(
        { businessDateFrom: date, businessDateTo: date },
        { headers },
      );
      if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
      return res.data.items.find((row) => row.businessDate === date) ?? null;
    },
  });
  const policy = useQuery({
    queryKey: ["cash", unit, "denominations"],
    enabled: canCount && close.isSuccess && close.data?.status !== "locked",
    retry: false,
    queryFn: async () => {
      const res = await listPolicies({ key }, { headers });
      if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
      return orderedDenominations(
        res.data.items.find((item) => item.key === key)?.value.denominations ?? [],
      );
    },
  });
  return { close, policy };
}

export function useCloseChange(
  unit: string,
  date: string,
  row: DayClose | null,
  onHold: (busy: boolean) => void,
) {
  const write = useCashWrite<DayClose>(unit, undefined, onHold);
  return {
    ...write,
    count: (denominations: DenominationCount[], streams?: DayCloseStreamCount[]) =>
      write.send(async (headers) => {
        const result = row
          ? await recountDayClose(row.id, { denominations, streams }, { headers })
          : await createDayClose({ businessDate: date, denominations, streams }, { headers });
        if (result.status !== 200 && result.status !== 201)
          throw new Error(`Unexpected status: ${result.status}`);
        return result.data;
      }, row?.version),
    lock: (note: string) =>
      row &&
      write.send(async (headers) => {
        const result = await lockDayClose(row.id, note ? { note } : {}, { headers });
        if (result.status !== 200) throw new Error(`Unexpected status: ${result.status}`);
        return result.data;
      }, row.version),
  };
}
