import { createExport, getExport, listExports, type Export } from "@cendekia/api-client/importer";
import { useQuery } from "@tanstack/react-query";

import { json } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import { isMaking, SCHOOL_COPY } from "../model/school-copy";

export const copiesKey = (unit: string) => ["school-copy", unit];

export const schoolCopyApi = {
  list: async (unit: string) => {
    const all = await readAll<Export>((page) => listExports({ limit: 200, ...page }, json(unit)));
    return all.filter(({ source }) => source === SCHOOL_COPY);
  },
  /** Semicolons, because Excel with Indonesian settings splits columns on them. */
  make: async (unit: string, key: string) => {
    await createExport(
      { source: SCHOOL_COPY, format: "zip", csvDelimiter: "semicolon" },
      { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
    );
  },
  link: async (unit: string, id: string) => {
    const response = await getExport(id, json(unit));
    if (response.status !== 200 || !response.data.resultUrl) throw new Error("No download link");
    return response.data.resultUrl;
  },
};

export const useCopies = (unit: string) =>
  useQuery({
    queryKey: copiesKey(unit),
    queryFn: () => schoolCopyApi.list(unit),
    refetchInterval: ({ state }) => (state.data?.some(isMaking) ? 3000 : false),
  });
