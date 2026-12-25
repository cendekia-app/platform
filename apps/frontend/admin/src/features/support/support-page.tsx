import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { TicketForm } from "./components/ticket-form";
import { TicketList } from "./components/ticket-list";

/** Every request for help from a school, wherever it came in, and how long it waited for an answer. */
export function SupportPage() {
  const [adding, setAdding] = useState(false);
  return (
    <Page>
      <PageHeader
        title={m.console_support()}
        actions={
          <Button variant="primary" onClick={() => setAdding(true)}>
            <PlusIcon aria-hidden />
            {m.console_ticket_new()}
          </Button>
        }
      />
      <Block>
        <TicketList />
      </Block>
      {adding && <TicketForm onClose={() => setAdding(false)} />}
    </Page>
  );
}
