import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

export function FamilyLiveGate({ title }: { title: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <Card pad>
          <p className="text-sm text-muted-foreground">{m.family_live()}</p>
        </Card>
      </Block>
    </Page>
  );
}
