import {
  listIncidents,
  type Incident,
  type ListIncidentsStatus,
} from "@cendekia/api-client/privacy";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** Personal-data incidents, newest first. */
export const useIncidents = (status?: ListIncidentsStatus) =>
  usePages<Incident>(["incidents", status], (cursor) =>
    ok(listIncidents({ status, cursor, limit: 50 }, readOptions)),
  );
