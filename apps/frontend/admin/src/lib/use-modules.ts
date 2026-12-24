import { listModuleCatalogue, type ModuleCatalogueItem } from "@cendekia/api-client/entitlement";
import { useQuery } from "@tanstack/react-query";

import { everyPage, ok, readOptions } from "./console-api";

/** The modules a licence can turn on, by the names the server gives them. */
export const useModules = () =>
  useQuery({
    queryKey: ["modules"],
    staleTime: Infinity,
    queryFn: () =>
      everyPage<ModuleCatalogueItem>((cursor) =>
        ok(listModuleCatalogue({ limit: 200, cursor }, readOptions)),
      ),
  });
