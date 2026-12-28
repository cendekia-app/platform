import { listConsoleTopUpRequests, type ConsoleTopUpRequest } from "@cendekia/api-client/billing";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** Credit top-ups whose bank transfer still has to be checked, the oldest waiting first as the server sends them. */
export const usePendingTopUps = () =>
  usePages<ConsoleTopUpRequest>(["billing", "pending"], (cursor) =>
    ok(listConsoleTopUpRequests({ status: "pending", cursor }, readOptions)),
  );
