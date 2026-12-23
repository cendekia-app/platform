import { listPlans, type Plan } from "@cendekia/api-client/billing";
import { useQuery } from "@tanstack/react-query";

import { everyPage, ok, readOptions } from "./console-api";

/** Every plan, and its name for a record that carries only the code. */
export function usePlans() {
  const { data } = useQuery({
    queryKey: ["billing", "plan-choices"],
    queryFn: () => everyPage<Plan>((cursor) => ok(listPlans({ limit: 200, cursor }, readOptions))),
  });
  const plans = data ?? [];
  return {
    plans,
    planName: (code: string) => plans.find((plan) => plan.code === code)?.name ?? code,
  };
}
