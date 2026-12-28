import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { useNumbering } from "../hooks/use-settings";
import { resetText, toWords } from "../model/number-format";
import type { NumberSeries } from "../model/settings-repository";
import { SeriesDialog } from "./series-dialog";

/** How each document of the school is numbered; somebody who may change it opens a row (0010 UX-005). */
export function NumberingPage({ canEdit }: { canEdit: boolean }) {
  const { unit, settings, query } = useNumbering();
  const [open, setOpen] = useState<NumberSeries>();
  const close = () => setOpen(undefined);
  return (
    <Page>
      <PageHeader title={m.nav_numbering()} />
      <Block>
        <Card>
          <CardHeader title={m.settings_series()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.length === 0 && (
                <EmptyState
                  title={m.settings_series_empty()}
                  description={m.settings_series_empty_hint()}
                />
              )
            }
          >
            {(series) => (
              <DataList
                columns={[
                  { label: m.settings_document(), main: true },
                  { label: m.settings_format(), width: "w-56", hide: "@xl" },
                  { label: m.settings_reset(), width: "w-28", hide: "@2xl" },
                  { label: m.settings_next(), width: "w-40", strong: true, align: "right" },
                ]}
                rows={series.map((one) => ({
                  key: one.id,
                  onClick: canEdit ? () => setOpen(one) : undefined,
                  cells: [
                    one.title,
                    toWords(one.format),
                    resetText[one.resetPeriod](),
                    one.nextNumber,
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {unit && open && (
        <SeriesDialog
          series={open}
          send={(change) => settings.renumber(unit, open, change)}
          onSaved={() => {
            void query.refetch();
            toast.success(m.settings_series_saved({ document: open.title }));
            close();
          }}
          onClose={close}
        />
      )}
    </Page>
  );
}
