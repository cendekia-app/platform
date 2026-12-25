import {
  listReconciliationRuns,
  type ListReconciliationRunsParams,
  type ReconciliationRun,
} from "@cendekia/api-client/finance";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** The nightly balance checks of every school, newest first. */
export const useRuns = (filter: Pick<ListReconciliationRunsParams, "unitId" | "status"> = {}) =>
  usePages<ReconciliationRun>(["runs", filter], (cursor) =>
    ok(listReconciliationRuns({ ...filter, cursor }, readOptions)),
  );
