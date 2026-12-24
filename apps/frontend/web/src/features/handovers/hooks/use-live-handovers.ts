import {
  correctHandoverDeposit,
  countHandover,
  resolveHandover,
  type Handover,
} from "@cendekia/api-client/finance";

import { useCashWrite } from "~/hooks/use-cash-write";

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
