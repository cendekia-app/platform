import {
  listConsoleUnits,
  listFoundations,
  type Foundation,
  type UnitSummary,
} from "@cendekia/api-client/org";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";

import { everyPage, ok, readOptions } from "./console-api";

async function loadDirectory() {
  const foundations = await everyPage<Foundation>((cursor) =>
    ok(listFoundations({ limit: 200, cursor }, readOptions)),
  );
  const units = await Promise.all(
    foundations.map(({ id: foundationId }) =>
      everyPage<UnitSummary>((cursor) =>
        ok(listConsoleUnits({ foundationId, limit: 200, cursor }, readOptions)),
      ),
    ),
  );
  return { foundations, units: units.flat() };
}

/**
 * Every foundation and unit by name. The console's records carry only their ids, and a person should never have to
 * read or type one. One request per foundation: fine for the first hundreds, then the API needs a list of all units.
 */
export function useDirectory() {
  const query = useQuery({
    queryKey: ["directory"],
    queryFn: loadDirectory,
    staleTime: 5 * 60_000,
  });
  const { data } = query;
  return useMemo(() => {
    const foundations = data?.foundations ?? [];
    const units = data?.units ?? [];
    const names = new Map([...foundations, ...units].map((item) => [item.id, item.name]));
    return {
      query,
      foundations,
      units,
      /** The record's name; its short id while the names are still loading or when it is gone. */
      nameOf: (id: string) => names.get(id) ?? `#${id.slice(-6)}`,
    };
  }, [data, query]);
}
