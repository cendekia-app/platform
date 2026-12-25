import type { Import, CreateImportRequest } from "@cendekia/api-client/importer";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Input } from "@cendekia/ui/components/input";
import { Page, PageHeader, Block } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useInfiniteQuery } from "@tanstack/react-query";
import { useQueryState } from "nuqs";
import { useRef, useState } from "react";

import { FormError } from "~/api/errors";
import { useRepositories } from "~/providers/repositories";

import { Review } from "./review";

const kinds = {
  workbook: m.imp_workbook,
  students: m.imp_students,
  guardians: m.imp_guardians,
  class_groups: m.imp_class_groups,
  staff: m.imp_staff,
};
export function ImportPage({ unit, write }: { unit: string; write: boolean }) {
  const [id, setId] = useQueryState("importId");
  const open = (value: string) => {
    void setId(value || null);
  };
  return (
    <Page>
      <PageHeader title={m.imp_title()} />
      {id ? (
        <Review id={id} unit={unit} write={write} back={() => open("")} />
      ) : (
        <>
          {write && (
            <Block>
              <Upload unit={unit} open={open} />
            </Block>
          )}
          <Block>
            <Earlier unit={unit} open={open} />
          </Block>
        </>
      )}
    </Page>
  );
}
type Props = { unit: string; open: (id: string) => void };
function Earlier({ unit, open }: Props) {
  const { importer } = useRepositories();
  const q = useInfiniteQuery({
    queryKey: ["imports", unit],
    queryFn: ({ pageParam }) => importer.imports(unit, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (p) => p.nextCursor,
    gcTime: 0,
  });
  if (q.isPending) return <Skeleton className="h-24 w-full" />;
  if (q.isError) return <Button onClick={() => void q.refetch()}>{m.imp_retry()}</Button>;
  const items = q.data.pages.flatMap((p) => p.items);
  if (!items.length) return <p>{m.imp_empty()}</p>;
  return (
    <Card>
      <CardHeader title={m.imp_history_import()} />
      <CardBody>
        <ul className="divide-y">
          {items.map((x) => (
            <li className="flex flex-wrap items-center justify-between gap-3 py-3" key={x.id}>
              <div className="grid min-w-0 gap-1">
                <strong className="wrap-anywhere">{x.fileName}</strong>
                <span className="text-sm text-muted-foreground">
                  {kinds[x.kind]()} ({formatDate(new Date(x.createdAt))})
                </span>
              </div>
              <Button onClick={() => open(x.id)}>{m.imp_review()}</Button>
            </li>
          ))}
        </ul>
        {q.hasNextPage && <Button onClick={() => void q.fetchNextPage()}>{m.imp_more()}</Button>}
      </CardBody>
    </Card>
  );
}
function Upload({ unit, open }: Props) {
  const { importer } = useRepositories();
  const [files, setFiles] = useState<File[]>([]);
  const [kind, setKind] = useState<Import["kind"]>("workbook");
  const [source, setSource] = useState<Import["source"]>("client_submission");
  const [today] = useState(() => formatIsoDate(new Date()));
  const [date, setDate] = useState(today);
  const { errors, check } = useFormCheck();
  const pending = useRef<{ key: string; body: CreateImportRequest } | null>(null);
  const template = useMutation({ mutationFn: () => importer.template(unit, kind) });
  const upload = useMutation({
    mutationFn: async () => {
      const file = files[0];
      if (!file) throw new FormError(m.imp_missing_file());
      pending.current ??= {
        key: crypto.randomUUID(),
        body: {
          uploadId: await importer.upload(unit, file),
          fileName: file.name,
          kind,
          source,
          provenance: {
            extractedOn: date,
            sourceUnit: { identifier: unit, namespace: "local_unit" },
            templateRevision: "1",
            origin: "school_workbook",
          },
        },
      };
      return importer.submit(unit, pending.current.key, pending.current.body);
    },
    onSuccess: (i) => open(i.id),
  });
  return (
    <Card>
      <CardHeader
        title={m.imp_upload()}
        actions={
          <Button
            variant="secondary"
            disabled={template.isPending}
            onClick={() => template.mutate()}
          >
            {m.imp_template()}
          </Button>
        }
      />
      <CardBody>
        <form
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            if (check(e.currentTarget) && !upload.isPending) upload.mutate();
          }}
        >
          <fieldset disabled={upload.isPending} className="grid gap-4 md:grid-cols-3">
            <Field label={m.imp_kind()}>
              <Select
                value={kind}
                options={Object.entries(kinds).map(([value, label]) => ({ value, label: label() }))}
                onValueChange={(v) => {
                  setKind(v as Import["kind"]);
                  setFiles([]);
                  pending.current = null;
                }}
              />
            </Field>
            <Field label={m.imp_source()}>
              <Select
                value={source}
                options={[
                  { value: "client_submission", label: m.imp_initial() },
                  { value: "correction", label: m.imp_correction() },
                ]}
                onValueChange={(v) => {
                  setSource(v as Import["source"]);
                  pending.current = null;
                }}
              />
            </Field>
            <Field label={m.imp_date()} error={errors.date}>
              <Input
                type="date"
                name="date"
                value={date}
                required
                max={today}
                onChange={(e) => {
                  setDate(e.target.value);
                  pending.current = null;
                }}
              />
            </Field>
            <Field className="md:col-span-3" label={m.imp_file()}>
              <FileDrop
                files={files}
                onFiles={(v) => {
                  setFiles(v);
                  pending.current = null;
                  upload.reset();
                }}
                maxBytes={5242880}
                multiple={false}
                accept={kind === "workbook" ? ".xlsx" : ".xlsx,.csv"}
                hint={kind === "workbook" ? "Excel (5 MB)" : "Excel, CSV (5 MB)"}
              />
            </Field>
          </fieldset>
          {(upload.isError || template.isError) && (
            <p role="alert">
              {upload.error instanceof FormError ? upload.error.message : m.imp_invalid()}
            </p>
          )}
          <div className="mt-4 flex justify-end">
            <Button type="submit" variant="primary" disabled={upload.isPending}>
              {upload.isPending ? m.imp_busy() : m.imp_start()}
            </Button>
          </div>
        </form>
      </CardBody>
    </Card>
  );
}
