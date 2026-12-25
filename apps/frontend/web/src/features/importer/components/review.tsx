import type { Import, ImportRow, ListImportRowsOutcome } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Block } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery, useMutation, useQueryClient, useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import { ErrorDownload } from "./error-download";

type Props = { unit: string; id: string; write: boolean; back: () => void };
const sheets = {
  students: m.imp_students,
  guardians: m.imp_guardians,
  staff: m.imp_staff,
  class_groups: m.imp_class_groups,
};
const filters = {
  all: m.imp_all,
  error: m.imp_error,
  warning: m.imp_warning,
  excluded: m.imp_skip,
};
const processing = (i?: Import) => i?.status === "validating" || i?.status === "committing";
export function Review(props: Props) {
  const { importer } = useRepositories();
  const { unit, id, back } = props;
  const q = useQuery({
    queryKey: ["import", unit, id],
    queryFn: () => importer.record(unit, id),
    refetchInterval: (q) => (processing(q.state.data) ? 1200 : false),
    gcTime: 0,
  });
  const record = q.data;
  const job = useQuery({
    queryKey: ["import-job", unit, record?.jobId],
    queryFn: () => importer.progress(unit, record!.jobId!),
    enabled: !!record?.jobId && processing(record),
    refetchInterval: 1200,
  });
  if (q.isPending) return <Skeleton className="h-48 w-full" />;
  if (!record)
    return (
      <PageMessage
        alert
        description={<Button onClick={() => void q.refetch()}>{m.imp_retry()}</Button>}
      >
        {m.imp_failed()}
      </PageMessage>
    );
  if (processing(record))
    return (
      <Block>
        <Card>
          <CardHeader title={m.imp_busy()} />
          <CardBody>
            <Progress aria-label={m.imp_busy()} value={job.data} />
          </CardBody>
        </Card>
      </Block>
    );
  const editable = record.status === "ready" || record.status === "has_errors";
  return (
    <>
      <Block>
        <Card>
          <CardHeader
            title={record.status === "committed" ? m.imp_committed() : m.imp_review()}
            actions={<Button onClick={back}>{m.imp_again()}</Button>}
          />
          <CardBody>
            <p className="wrap-anywhere">{record.fileName}</p>
            {!editable && record.status !== "committed" && (
              <output>{record.status === "expired" ? m.imp_expired() : m.imp_invalid()}</output>
            )}
            {record.issues.map((x, n) => (
              <p key={n} role="alert">
                {x.message}
              </p>
            ))}
            <dl className="divide-y">
              {record.counts.map((c) => (
                <div className="grid gap-1 py-3 text-sm sm:grid-cols-4" key={c.sheet}>
                  <dt className="font-semibold">{sheets[c.sheet]()}</dt>
                  <dd className="sm:col-span-3">
                    {m.imp_summary({
                      created: c.create,
                      updated: c.update,
                      same: c.unchanged,
                      errors: c.error,
                      skipped: c.excluded,
                    })}
                  </dd>
                </div>
              ))}
            </dl>
            {editable && (record.warningsCount > 0 || record.status === "has_errors") && (
              <ErrorDownload unit={unit} id={id} />
            )}
          </CardBody>
        </Card>
      </Block>
      {editable && <Rows {...props} key={record.version} record={record} />}
    </>
  );
}
function Rows({ unit, id, record, write, back }: Props & { record: Import }) {
  const { importer } = useRepositories();
  const client = useQueryClient();
  const [filter, setFilter] = useState<ListImportRowsOutcome | "all">(
    record.status === "has_errors" ? "error" : record.warningsCount ? "warning" : "all",
  );
  const [sheet, setSheet] = useState<"all" | ImportRow["sheet"]>("all");
  const [ack, setAck] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [key] = useState(() => crypto.randomUUID());
  const q = useInfiniteQuery({
    queryKey: ["import-rows", unit, id, record.version, filter, sheet],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      importer.rows(
        unit,
        id,
        filter === "all" ? undefined : filter,
        pageParam,
        sheet === "all" ? undefined : sheet,
      ),
    getNextPageParam: (p) => p.nextCursor,
    gcTime: 0,
  });
  const action = useMutation({
    mutationFn: async (item: ImportRow | "commit" | "cancel") => {
      if (item === "cancel") {
        await importer.cancel(unit, record);
        return;
      }
      return item === "commit"
        ? importer.approve(unit, record, ack, key)
        : importer.exclude(unit, record, item, !item.excluded);
    },
    onSuccess: (result) => {
      if (!result) {
        back();
        return;
      }
      client.setQueryData(["import", unit, id], result);
      void client.invalidateQueries({ queryKey: ["import", unit, id] });
    },
    onError: () => {
      void client.invalidateQueries({ queryKey: ["import", unit, id] });
    },
  });
  const items = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <Block>
      <Card>
        <CardHeader
          title={confirm ? m.imp_commit() : m.imp_review()}
          actions={
            <div className="flex flex-wrap gap-2">
              <Select
                aria-label={m.imp_kind()}
                value={sheet}
                onValueChange={(v) => setSheet(v as typeof sheet)}
                options={[
                  { value: "all", label: m.imp_workbook() },
                  ...record.counts.map((c) => ({ value: c.sheet, label: sheets[c.sheet]() })),
                ]}
              />
              <Select
                aria-label={m.imp_all()}
                value={filter}
                onValueChange={(v) => setFilter(v as keyof typeof filters)}
                options={Object.entries(filters).map(([value, label]) => ({
                  value,
                  label: label(),
                }))}
              />
            </div>
          }
        />
        <CardBody>
          {q.isPending ? (
            <Skeleton className="h-40 w-full" />
          ) : q.isError ? (
            <Button onClick={() => void q.refetch()}>{m.imp_retry()}</Button>
          ) : !items.length ? (
            <p>{m.imp_no_rows()}</p>
          ) : (
            <ul className="divide-y">
              {items.map((r) => (
                <li
                  className="flex flex-wrap items-center justify-between gap-3 py-3"
                  key={r.sheet + r.rowNumber}
                >
                  <div className="grid min-w-0 gap-1 text-sm">
                    <strong>
                      {sheets[r.sheet]()} ({m.imp_row({ n: r.rowNumber })})
                    </strong>
                    <span className="wrap-anywhere">
                      {Object.values(r.display).filter(Boolean).join(", ")}
                    </span>
                    {r.issues.map((issue, i) => (
                      <p key={i}>
                        {issue.column && <strong>{issue.column}. </strong>}
                        {issue.message}
                      </p>
                    ))}
                  </div>
                  {write && !confirm && (
                    <Button disabled={action.isPending} onClick={() => action.mutate(r)}>
                      {r.excluded ? m.imp_restore() : m.imp_omit()}
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          )}
          {q.hasNextPage && (
            <Button disabled={q.isFetchingNextPage} onClick={() => void q.fetchNextPage()}>
              {m.imp_more()}
            </Button>
          )}
          {action.isError && <p role="alert">{m.imp_changed()}</p>}
          {write && (
            <div className="mt-4 grid gap-4">
              {record.warningsCount > 0 && (
                <label className="flex items-center gap-2">
                  <Checkbox
                    aria-label={m.imp_ack()}
                    checked={ack}
                    onCheckedChange={(v) => setAck(v === true)}
                  />
                  {m.imp_ack()}
                </label>
              )}
              <div className="flex flex-wrap justify-end gap-2">
                <Button
                  disabled={action.isPending}
                  onClick={() => (confirm ? setConfirm(false) : action.mutate("cancel"))}
                >
                  {confirm ? m.imp_review() : m.imp_cancel()}
                </Button>
                <Button
                  variant="primary"
                  disabled={
                    action.isPending ||
                    record.status !== "ready" ||
                    (record.warningsCount > 0 && !ack) ||
                    q.isError ||
                    q.isPending
                  }
                  onClick={() => (confirm ? action.mutate("commit") : setConfirm(true))}
                >
                  {confirm ? m.imp_approve() : m.imp_commit()}
                </Button>
              </div>
            </div>
          )}
        </CardBody>
      </Card>
    </Block>
  );
}
