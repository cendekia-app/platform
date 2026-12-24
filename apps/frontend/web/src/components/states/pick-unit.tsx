import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

import { PageMessage } from "./page-message";

/** A page about one unit asks for a unit first. */
export function PickUnit({ title }: { title: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Block>
        <PageMessage>{m.sub_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}
