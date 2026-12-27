import { listAgreements, type Agreement } from "@cendekia/api-client/entitlement";
import { useQuery } from "@tanstack/react-query";

import { everyPage, ok, readOptions } from "./console-api";

/** Every agreement with a foundation; the overview, the customer list and the agreement list all read this once. */
export const useAgreements = () =>
  useQuery({
    queryKey: ["agreements"],
    queryFn: () =>
      everyPage<Agreement>((cursor) => ok(listAgreements({ limit: 200, cursor }, readOptions))),
  });
