import {
  listRegionalChecks,
  recordRegionalCheck,
  type RecordRegionalCheckRequest,
} from "@cendekia/api-client/finance";
import { useInfiniteQuery, useMutation } from "@tanstack/react-query";
import { useRef } from "react";

import { readOptions, writeOptions } from "./console-api";

export function useRegional(unit: string) {
  const retry = useRef<{ body: string; key: string } | null>(null);
  const history = useInfiniteQuery({
    queryKey: ["regional", unit],
    initialPageParam: "",
    queryFn: async ({ pageParam, signal }) => {
      const response = await listRegionalChecks(
        unit,
        { limit: 10, cursor: pageParam || undefined },
        { ...readOptions, signal },
      );
      if (response.status !== 200) throw new Error();
      return response.data;
    },
    getNextPageParam: (page) => page.nextCursor || undefined,
  });
  const save = useMutation({
    networkMode: "always",
    mutationFn: async (input: RecordRegionalCheckRequest) => {
      const body = JSON.stringify(input);
      if (retry.current?.body !== body) retry.current = { body, key: crypto.randomUUID() };
      const result = await recordRegionalCheck(unit, input, writeOptions(retry.current.key));
      if (result.status !== 201) throw new Error();
      retry.current = null;
    },
    onSuccess: async () => {
      await history.refetch();
    },
  });
  return { history, save };
}
