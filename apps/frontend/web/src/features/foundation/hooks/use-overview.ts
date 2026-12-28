import { getFoundationOverview, type UnitsOverview } from "@cendekia/api-client/consolidation";
import { useQuery } from "@tanstack/react-query";

import { ok } from "~/api/desk-requests";

/** Every school of the foundation today. */
export const useOverview = (foundation: string) =>
  useQuery({
    queryKey: ["foundation", foundation, "overview"],
    queryFn: () =>
      ok<UnitsOverview>(getFoundationOverview({ headers: { "X-Foundation-ID": foundation } })),
  });
