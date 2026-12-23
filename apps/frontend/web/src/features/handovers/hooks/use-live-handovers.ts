import { getMyAccount } from "@cendekia/api-client/auth";
import {
  correctHandoverDeposit,
  countHandover,
  resolveHandover,
  type Handover,
} from "@cendekia/api-client/finance";
import { useQuery } from "@tanstack/react-query";

import { useCashWrite } from "~/hooks/use-cash-write";

type Change =
  | { countedAmount: number }
  | { note: string }
  | { depositLineId: string; correctAmount: number; reason: string };

/** The signed-in staff record, which may not count or resolve its own envelope. */
export function useMyStaffId(unit: string) {
  const query = useQuery({
    queryKey: ["cash", unit, "me"],
    queryFn: async () => {
      const me = await getMyAccount({ headers: { "X-Unit-ID": unit } });
      return (me.status === 200 && me.data.account?.staffId) || null;
    },
  });
  return { staffId: query.data ?? null, ready: !query.isPending };
}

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
