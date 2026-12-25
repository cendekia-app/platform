import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";

import { useOverview } from "../hooks/use-overview";
import { schoolsExport, SchoolsTable } from "./schools-table";

/** Every school of the foundation; opening one switches to it (spec 0054, FR-001). */
export function SchoolsPage({
  foundation,
  onOpen,
}: {
  foundation: string;
  onOpen: (unit: string) => void;
}) {
  const query = useOverview(foundation);
  const units = query.data?.units;
  return (
    <Page>
      <PageHeader
        title={m.foundation_schools()}
        actions={
          units?.length ? (
            <ExportMenu subject={m.foundation_export()} table={() => schoolsExport(units)} />
          ) : undefined
        }
      >
        <p className="text-sm text-muted-foreground">{m.foundation_schools_hint()}</p>
      </PageHeader>
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              units?.length === 0 && (
                <EmptyState title={m.foundation_empty()} description={m.foundation_empty_hint()} />
              )
            }
          >
            {(data) => <SchoolsTable units={data.units} onOpen={onOpen} />}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}
