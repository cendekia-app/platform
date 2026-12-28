import type { ApiKey } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CodeIcon, KeyIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { PickUnit } from "~/components/states/pick-unit";

import { integrationKeys } from "../hooks/integration-api";
import type { Access } from "../model/access";
import { GuideSheet } from "./guide-sheet";
import { KeyDialog } from "./key-dialog";
import { KeysCard } from "./keys-card";
import { SecretDialog } from "./secret-dialog";
import { WebhooksCard } from "./webhooks-card";

/** Which other systems may read the school's records, and where the school sends word of a change (spec 0058). */
export function ApiPage({ unit, can }: { unit: string | null; can: Access }) {
  if (!unit) return <PickUnit title={m.nav_api()} />;
  return <Integrations key={unit} unit={unit} can={can} />;
}

function Integrations({ unit, can }: { unit: string; can: Access }) {
  const client = useQueryClient();
  const [open, setOpen] = useState<"ask" | "guide">();
  // Kept here only: the key itself is shown once and never read again.
  const [issued, issue] = useState<{ key: ApiKey; secret: string }>();
  const ask = can.askKey && (
    <Button variant="primary" onClick={() => setOpen("ask")}>
      <KeyIcon aria-hidden />
      {m.api_ask()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.nav_api()}
        actions={
          <>
            <Button onClick={() => setOpen("guide")}>
              <CodeIcon aria-hidden />
              {m.api_guide()}
            </Button>
            {ask && <span className="contents max-sm:hidden">{ask}</span>}
          </>
        }
      />
      <Block className="grid gap-3">
        <KeysCard unit={unit} can={can} />
        {can.readWebhooks && <WebhooksCard unit={unit} can={can} />}
      </Block>
      {ask && <ActionDock>{ask}</ActionDock>}
      {open === "guide" && <GuideSheet onClose={() => setOpen(undefined)} />}
      {open === "ask" && (
        <KeyDialog
          unit={unit}
          onSaved={(made) => {
            setOpen(undefined);
            issue(made);
            void client.invalidateQueries({ queryKey: integrationKeys.keys(unit) });
          }}
          onClose={() => setOpen(undefined)}
        />
      )}
      {issued && (
        <SecretDialog
          title={m.api_secret_title()}
          about={issued.key.test ? m.api_secret_test() : m.api_secret_live()}
          label={m.api_secret()}
          secret={issued.secret}
          onClose={() => issue(undefined)}
        />
      )}
    </Page>
  );
}
