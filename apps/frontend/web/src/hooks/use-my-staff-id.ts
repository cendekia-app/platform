import { getMyAccount } from "@cendekia/api-client/auth";
import { useQuery } from "@tanstack/react-query";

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
