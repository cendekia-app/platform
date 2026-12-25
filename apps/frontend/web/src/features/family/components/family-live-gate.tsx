import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

export function FamilyLiveGate({ title }: { title: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <Card className="p-5 text-sm text-muted-foreground">{m.family_live()}</Card>
      </Block>
    </Page>
  );
}
