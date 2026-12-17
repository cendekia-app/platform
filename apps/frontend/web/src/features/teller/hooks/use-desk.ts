import { skipToken, useQuery, useQueryClient } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";

import type { TellerRepository, Desk, Deposit, Counts } from "../model/teller-repository";
import { demoDesk } from "./demo-desk";

// The demo shell has one synthetic signed-in teller. The shell evicts unit queries on switch.
export function useDesk() {
  const [unit] = useActiveUnit();
  const client = useQueryClient();
  const queryKey = ["teller", unit, import.meta.env.VITE_API_MOCK];
  const { data } = useQuery({
    queryKey,
    queryFn: skipToken,
    gcTime: Infinity,
    initialData: () => {
      if (import.meta.env.VITE_API_MOCK !== "true" || !unit) return null;
      const repository: TellerRepository = demoDesk();
      return { repository, desk: repository.mine() };
    },
  });
  if (!data) return null;
  function update(desk: Desk) {
    client.setQueryData(queryKey, { ...data, desk });
    return desk;
  }
  return {
    unit,
    desk: data.desk,
    deposit: (input: Deposit) => update(data.repository.deposit(input)),
    handover: (counts: Counts) => update(data.repository.handover(counts)),
  };
}
export type Session = NonNullable<ReturnType<typeof useDesk>>;
