import type { ResidentLeave } from "@cendekia/api-client/boarding";
import { useQuery } from "@tanstack/react-query";

import { boardingApi, keys } from "./boarding-api";

/** The name of the guardian whose word a leave follows; nothing for a trip with staff. */
export function useAgreed(unit: string, leave: ResidentLeave | undefined): string | undefined {
  const { studentId = "", guardianId } = leave ?? {};
  const options = useQuery({
    queryKey: keys.options(unit, studentId),
    queryFn: () => boardingApi.options(unit, studentId),
    enabled: !!guardianId,
    gcTime: 0,
  });
  return options.data?.guardians.find(({ id }) => id === guardianId)?.name;
}
