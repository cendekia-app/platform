import type { Export } from "@cendekia/api-client/importer";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useInfiniteQuery, useMutation } from "@tanstack/react-query";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PageMessage } from "~/components/states/page-message";
import { download } from "~/lib/import-report";
import { useRepositories } from "~/providers/repositories";

const sourceNames: Record<string, () => string> = {
  "people.students": m.imp_students,
  "people.guardians": m.imp_guardians,
  "people.staff": m.imp_staff,
  "roster.class_groups": m.imp_class_groups,
  "roster.enrolments": m.imp_placed,
  import_errors: m.imp_errors,
};
const statuses = {
  queued: m.imp_queued,
  running: m.imp_running,
  succeeded: m.imp_succeeded,
  expired: m.imp_expired,
  failed: m.imp_export_failed,
};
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
  const q = useInfiniteQuery({
    queryKey: ["exports", unit],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => importer.exports(unit, pageParam),
    getNextPageParam: (p) => p.nextCursor,
    refetchInterval: (q) =>
      q.state.data?.pages.some((p) =>
        p.items.some((x) => x.status === "running" || x.status === "queued"),
      )
        ? 2000
        : false,
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <Page>
      <PageHeader title={m.imp_exports()} />
      <Block>
        {q.isPending ? (
          <Skeleton className="h-40 w-full" />
        ) : q.isError ? (
          <PageMessage
            alert
            description={<Button onClick={() => void q.refetch()}>{m.imp_retry()}</Button>}
          >
            {m.imp_failed()}
          </PageMessage>
        ) : !items.length ? (
          <PageMessage>{m.imp_export_empty()}</PageMessage>
        ) : (
          <Card>
            <CardBody>
              <ul className="divide-y">
                {items.map((x) => (
                  <FileRow key={x.id} unit={unit} item={x} />
                ))}
              </ul>
              {q.hasNextPage && (
                <Button disabled={q.isFetchingNextPage} onClick={() => void q.fetchNextPage()}>
                  {m.imp_more()}
                </Button>
              )}
            </CardBody>
          </Card>
        )}
      </Block>
    </Page>
  );
}
function FileRow({ unit, item: x }: { unit: string; item: Export }) {
  const { importer } = useRepositories();
  const file = useMutation({
    mutationFn: async () => {
      const result = await importer.result(unit, x.id);
      if (!result.resultUrl) throw new Error("expired");
      download(result.resultUrl);
    },
  });
  return (
    <li className="grid items-center gap-2 py-4 text-sm sm:grid-cols-4">
      <div className="grid gap-1">
        <strong>
          {(sourceNames[x.source] ?? m.imp_exports)()} ({x.format === "xlsx" ? "Excel" : "CSV"})
        </strong>
        <span className="text-muted-foreground">{formatDate(new Date(x.createdAt))}</span>
      </div>
      <span>{statuses[x.status]()}</span>
      <span className="tabular-nums">
        {x.rowCount !== undefined && m.imp_count({ n: x.rowCount })}
      </span>
      {x.status === "succeeded" && (
        <Button
          className="sm:justify-self-end"
          disabled={file.isPending}
          onClick={() => file.mutate()}
        >
          {m.imp_download()}
        </Button>
      )}
      {file.isError && <span role="alert">{m.imp_download_error()}</span>}
    </li>
  );
}
