import {
  listSupportTickets,
  type ListSupportTicketsParams,
  type SupportTicket,
} from "@cendekia/api-client/billing";

import { ok, readOptions } from "./console-api";
import { usePages } from "./use-pages";

/** Support tickets, newest first, narrowed by the server. */
export const useTickets = (filter: Pick<ListSupportTicketsParams, "foundationId" | "status">) =>
  usePages<SupportTicket>(["tickets", filter], (cursor) =>
    ok(listSupportTickets({ ...filter, cursor, limit: 50 }, readOptions)),
  );
