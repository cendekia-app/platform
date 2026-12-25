import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

import { PageMessage } from "~/components/states/page-message";

import { CentralPageCard } from "./page-card";
import { SharedFormsCard } from "./shared-forms-card";

/** The office of the foundation keeps the one page that shows all its schools (spec 0057 FR-002). */
export function CentralPage({ unit, canChange }: { unit: string | null; canChange: boolean }) {
  return (
    <Page>
      <PageHeader title={m.central_page()}>
        <p className="text-sm text-muted-foreground">{m.central_page_about()}</p>
      </PageHeader>
      <Block>
        {unit ? (
          <CentralPageCard unit={unit} canChange={canChange} />
        ) : (
          <PageMessage>{m.central_page_pick()}</PageMessage>
        )}
      </Block>
      {unit && (
        <Block>
          <SharedFormsCard unit={unit} canChange={canChange} />
        </Block>
      )}
    </Page>
  );
}
