import { listActivations, type Activation } from "@cendekia/api-client/entitlement";
import { skipToken, useQuery } from "@tanstack/react-query";

import { everyPage, ok, readOptions } from "./console-api";

/** The modules a licence turns on, school by school; nothing is read until the licence is known. */
export const useActivations = (agreement: string | undefined) =>
  useQuery({
    queryKey: ["activations", agreement],
    queryFn: agreement
      ? () =>
          everyPage<Activation>((cursor) =>
            ok(listActivations(agreement, { limit: 200, cursor }, readOptions)),
          )
      : skipToken,
  });
