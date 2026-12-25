import type { SupportTicket, SupportTicketStatus } from "@cendekia/api-client/billing";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { useDirectory } from "~/lib/directory";
import { useTickets } from "~/lib/use-tickets";
import { reporterRoles, ticketCategories, ticketStates } from "~/lib/words";

import { TicketForm } from "./ticket-form";
import { TicketSheet } from "./ticket-sheet";

type Filter = "all" | SupportTicketStatus;
const filters: Filter[] = ["all", "open", "responded", "resolved"];

/** Tickets, newest first; with a `foundation`, only the ones its schools sent. */
export function TicketList({ foundation }: { foundation?: string }) {
  const [filter, setFilter] = useState<Filter>("all");
  const [search, setSearch] = useState("");
  const [open, setOpen] = useState<string>();
  const [adding, setAdding] = useState(false);
  const { nameOf } = useDirectory();
  const pages = useTickets({
    foundationId: foundation,
    status: filter === "all" ? undefined : filter,
  });
  const needle = search.trim().toLowerCase();
  const shown = pages.items.filter((item) =>
    `${item.summary} ${nameOf(item.foundationId)}`.toLowerCase().includes(needle),
  );
  const picked = pages.items.find((item) => item.id === open);
  return (
    <>
      <RecordList<SupportTicket>
        title={foundation ? m.console_support() : undefined}
        actions={
          foundation && <Button onClick={() => setAdding(true)}>{m.console_ticket_new()}</Button>
        }
        toolbar={
          <Toolbar
            inset
            search={search}
            onSearch={setSearch}
            placeholder={m.console_ticket_search()}
            status={{
              value: filter,
              onChange: setFilter,
              label: m.console_status(),
              options: filters.map((value) => ({
                value,
                label: value === "all" ? m.console_all() : ticketStates[value].label(),
              })),
            }}
          />
        }
        pages={pages}
        shown={shown}
        columns={[
          { label: m.console_summary(), main: true },
          { label: m.console_ticket_category(), width: "w-32", hide: "@2xl" },
          { label: m.console_ticket_reporter(), width: "w-32", hide: "@3xl" },
          { label: m.console_ticket_received(), width: "w-40", hide: "@xl" },
          { label: m.console_status(), width: "w-28", strong: true },
        ]}
        row={(item) => ({
          key: item.id,
          onClick: () => setOpen(item.id),
          cells: [
            <TwoLine
              key="summary"
              title={item.summary}
              note={foundation ? undefined : nameOf(item.foundationId)}
            />,
            ticketCategories[item.category](),
            reporterRoles[item.reporterRole](),
            formatDateTime(new Date(item.receivedAt)),
            <Badge key="state" tone={ticketStates[item.status].tone}>
              {ticketStates[item.status].label()}
            </Badge>,
          ],
        })}
        empty={{
          title: filter === "all" ? m.console_tickets_none() : m.console_no_match(),
          description: filter === "all" ? m.console_tickets_none_next() : undefined,
        }}
      />
      {picked && <TicketSheet ticket={picked} onClose={() => setOpen(undefined)} />}
      {adding && <TicketForm foundation={foundation} onClose={() => setAdding(false)} />}
    </>
  );
}
