import { listSignups, type ListSignupsParams, type Signup } from "@cendekia/api-client/billing";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** Requests to join Cendekia; the server puts those that wait for an answer in the order they came. */
export const useSignUps = (state: ListSignupsParams["state"]) =>
  usePages<Signup>(["billing", "sign-ups", state], (cursor) =>
    ok(listSignups({ state, cursor }, readOptions)),
  );
