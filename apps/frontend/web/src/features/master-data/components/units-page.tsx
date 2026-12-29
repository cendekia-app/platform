import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
export function UnitsPage() {
  return (
    <Page>
      <PageHeader title={m.institution_units_title()} />
      <Block>
        <Card pad>{m.institution_units_live()}</Card>
      </Block>
    </Page>
  );
}
