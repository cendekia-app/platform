import { useQuery } from "@tanstack/react-query";

import { isClientError } from "~/api/errors";

import { preview } from "./attendance-api";

export function useRegisterPreview(unit: string, classGroup: string, day: string, enabled = true) {
  return useQuery({
    queryKey: ["attendance-register", unit, classGroup, day],
    queryFn: async ({ client, queryKey, signal }) => {
      try {
        return await preview(unit, classGroup, day);
      } catch (error) {
        if (isClientError(error) && !signal.aborted) client.setQueryData(queryKey, null);
        throw error;
      }
    },
    enabled,
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
}
