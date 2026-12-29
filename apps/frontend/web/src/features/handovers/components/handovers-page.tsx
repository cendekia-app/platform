import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

import { LiveHandovers, type Actions } from "./live-handovers";

export function HandoversPage({ canAct, unit, ...actions }: Actions & { unit?: string | null }) {
  return unit ? (
    <LiveHandovers unit={unit} canAct={canAct} {...actions} />
  ) : (
    <Page>
      <PageHeader title={m.nav_handovers()} />
      <Block>
        <Card pad>{m.handover_live()}</Card>
      </Block>
    </Page>
  );
}
