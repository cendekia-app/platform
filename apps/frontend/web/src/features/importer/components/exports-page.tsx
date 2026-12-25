import type { Export } from "@cendekia/api-client/importer";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { NotFoundScreen } from "~/components/states/not-found-screen";
import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

const sourceNames: Record<string, () => string> = {
  "people.students": m.imp_students,
  "people.guardians": m.imp_guardians,
  "people.staff": m.imp_staff,
  "roster.class_groups": m.imp_class_groups,
  "roster.enrolments": m.imp_enrolments,
  import_errors: m.imp_error_report,
};
const marks: Record<Export["status"], { tone: BadgeTone; text: () => string }> = {
  queued: { tone: "neutral", text: m.imp_queued },
  running: { tone: "info", text: m.imp_running },
  succeeded: { tone: "success", text: m.imp_succeeded },
  expired: { tone: "neutral", text: m.imp_expired },
  failed: { tone: "danger", text: m.imp_state_failed },
};
const isWaiting = ({ status }: Export) => status === "running" || status === "queued";

export function ExportsPage({
  unit,
  enabled,
  can,
}: {
  unit: string | null;
  enabled: boolean;
  can: boolean;
}) {
  return unit && enabled && can ? <History key={unit} unit={unit} /> : <NotFoundScreen />;
}

function History({ unit }: { unit: string }) {
  const { importer } = useRepositories();
  const query = useInfiniteQuery({
    queryKey: ["exports", unit],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => importer.exports(unit, pageParam),
    getNextPageParam: (page) => page.nextCursor,
    select: (data) => data.pages.flatMap((page) => page.items),
    refetchInterval: ({ state }) =>
      state.data?.pages.some((page) => page.items.some(isWaiting)) ? 2000 : false,
  });
  return (
    <Page>
      <PageHeader title={m.imp_exports()} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.length === 0 && (
                <EmptyState
                  icon={<DownloadSimpleIcon />}
                  title={m.imp_export_empty()}
                  description={m.imp_export_empty_hint()}
                />
              )
            }
          >
            {(items) => (
              <DataList
                columns={[
                  { label: m.imp_file(), main: true },
                  { label: m.imp_made(), width: "w-32", hide: "@xl" },
                  { label: m.imp_row_count(), width: "w-24", align: "right", hide: "@2xl" },
                  { label: m.imp_state(), width: "w-40", hide: "@xl" },
                  { label: m.imp_download(), width: "w-28", align: "right" },
                ]}
                rows={items.map((item) => ({ key: item.id, cells: fileCells(unit, item) }))}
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
      </Block>
    </Page>
  );
}

function fileCells(unit: string, item: Export) {
  const mark = marks[item.status];
  const state = <Badge tone={mark.tone}>{mark.text()}</Badge>;
  const made = formatDate(new Date(item.createdAt), { month: "short" });
  return [
    <span key="file" className="flex min-w-0 flex-col gap-1">
      <span className="wrap-anywhere">
        {(sourceNames[item.source] ?? m.imp_exports)()} ({item.format === "xlsx" ? "Excel" : "CSV"})
      </span>
      <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-normal text-muted-foreground @xl:hidden">
        {state}
        {made}
      </span>
    </span>,
    made,
    item.rowCount === undefined ? "–" : formatNumber(item.rowCount),
    <span key="state">{state}</span>,
    item.status === "succeeded" ? <Download key="get" unit={unit} id={item.id} /> : null,
  ];
}

function Download({ unit, id }: { unit: string; id: string }) {
  const { importer } = useRepositories();
  const file = useMutation({
    mutationFn: async () => {
      const { resultUrl } = await importer.result(unit, id);
      if (!resultUrl) throw new Error("expired");
      download(resultUrl);
    },
    onError: () => toast.error(m.imp_download_error()),
  });
  return (
    <Button loading={file.isPending} onClick={() => file.mutate()}>
      {m.imp_download()}
    </Button>
  );
}
