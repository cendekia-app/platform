import type { Import } from "@cendekia/api-client/importer";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataRow } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ClockCounterClockwiseIcon, FileXlsIcon, UploadSimpleIcon } from "@phosphor-icons/react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { useRepositories } from "~/providers/repositories";

import { importMark, kindText } from "../model/import-text";
import { Review } from "./review";
import { UploadDialog } from "./upload-dialog";

/** Files a school sent in: choose one, check what it changes, then save it (spec 0008). */
export function ImportPage({ unit, write }: { unit: string; write: boolean }) {
  const [id, setId] = useQueryState("importId", { history: "push" });
  const [choosing, choose] = useState(false);
  if (id) return <Review id={id} unit={unit} write={write} back={() => void setId(null)} />;
  const start = write && (
    <Button variant="primary" onClick={() => choose(true)}>
      <UploadSimpleIcon aria-hidden />
      {m.imp_new()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.imp_title()}
        actions={start && <span className="contents max-sm:hidden">{start}</span>}
      />
      <Block>
        <Earlier unit={unit} open={(one) => void setId(one)} />
      </Block>
      {start && <ActionDock>{start}</ActionDock>}
      {choosing && (
        <UploadDialog
          unit={unit}
          onClose={() => choose(false)}
          onSent={(sent) => {
            choose(false);
            void setId(sent.id);
          }}
        />
      )}
    </Page>
  );
}

function Earlier({ unit, open }: { unit: string; open: (id: string) => void }) {
  const { importer } = useRepositories();
  const query = useInfiniteQuery({
    queryKey: ["imports", unit],
    queryFn: ({ pageParam }) => importer.imports(unit, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page) => page.nextCursor,
    select: (data) => data.pages.flatMap((page) => page.items),
    gcTime: 0,
  });
  return (
    <Card>
      <CardHeader icon={<ClockCounterClockwiseIcon />} title={m.imp_history_import()} />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.length === 0 && (
            <EmptyState
              icon={<FileXlsIcon />}
              title={m.imp_empty()}
              description={m.imp_empty_hint()}
            />
          )
        }
      >
        {(items) => (
          <DataList
            columns={[
              { label: m.imp_file(), main: true },
              { label: m.imp_kind(), width: "w-44", hide: "@2xl" },
              { label: m.imp_sent(), width: "w-36", hide: "@xl" },
              { label: m.imp_state(), width: "w-36" },
            ]}
            rows={items.map((item) => fileRow(item, () => open(item.id)))}
          />
        )}
      </ListState>
      {query.hasNextPage && (
        <CardFooter>
          <Button loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
            {m.imp_more()}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}

function fileRow(item: Import, onClick: () => void): DataRow {
  const mark = importMark[item.status];
  const sent = formatDate(new Date(item.createdAt), { month: "short" });
  return {
    key: item.id,
    onClick,
    cells: [
      <span key="file" className="flex min-w-0 flex-col gap-0.5">
        <span className="wrap-anywhere">{item.fileName}</span>
        <span className="text-xs font-normal text-muted-foreground @xl:hidden">{sent}</span>
      </span>,
      kindText[item.kind](),
      sent,
      <Badge key="state" tone={mark.tone}>
        {mark.text()}
      </Badge>,
    ],
  };
}
