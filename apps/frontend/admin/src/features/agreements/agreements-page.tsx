import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { AgreementForm } from "./components/agreement-form";
import { AgreementList } from "./components/agreement-list";

/** Every foundation's licence: what they pay for, how many students it covers and when it ends. */
export function AgreementsPage() {
  const [adding, setAdding] = useState(false);
  return (
    <Page>
      <PageHeader
        title={m.console_agreements()}
        actions={
          <Button variant="primary" onClick={() => setAdding(true)}>
            <PlusIcon aria-hidden />
            {m.console_agreement_new()}
          </Button>
        }
      />
      <Block>
        <AgreementList />
      </Block>
      {adding && <AgreementForm onClose={() => setAdding(false)} />}
    </Page>
  );
}
