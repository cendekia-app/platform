import { getBusinessDay } from "@cendekia/api-client/finance";
import { useQuery } from "@tanstack/react-query";

export function useBusinessDay(unit: string | null) {
  return useQuery({
    queryKey: ["cash", unit, "business-day"],
    enabled: !!unit && import.meta.env.VITE_API_MOCK !== "true",
    retry: false,
    staleTime: 30000,
    refetchInterval: 60000,
    queryFn: async () => {
      if (!unit) return null;
      const res = await getBusinessDay({ headers: { "X-Unit-ID": unit } });
      return res.status === 200 ? res.data : null;
    },
  });
}
