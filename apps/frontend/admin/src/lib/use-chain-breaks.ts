import { listChainBreaks, type ChainBreak } from "@cendekia/api-client/audit";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** Places where an audit record no longer matches its seal; pass `false` for the ones nobody has settled. */
export const useChainBreaks = (resolved?: boolean) =>
  usePages<ChainBreak>(["chain-breaks", resolved], (cursor) =>
    ok(listChainBreaks({ resolved, cursor, limit: 50 }, readOptions)),
  );
