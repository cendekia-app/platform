import type { CreateImportRequest, Import } from "@cendekia/api-client/importer";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { useMutation } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { useRepositories } from "~/providers/repositories";

import { kindText } from "../model/import-text";

const maxBytes = 5 * 1024 * 1024;

/** Chooses the file and says what it holds. Nothing is saved until its result was looked at. */
export function UploadDialog({
  unit,
  onClose,
  onSent,
}: {
  unit: string;
  onClose: () => void;
  onSent: (sent: Import) => void;
}) {
  const { importer } = useRepositories();
  const [files, setFiles] = useState<File[]>([]);
  const [kind, setKind] = useState<Import["kind"]>("workbook");
  const [source, setSource] = useState<Import["source"]>("client_submission");
  const [today] = useState(() => formatIsoDate(new Date()));
  const [date, setDate] = useState(today);
  // A retry after a lost answer sends the file that already arrived once more under the same key.
  const sent = useRef<{ key: string; body: CreateImportRequest } | null>(null);
  const workbook = kind === "workbook";
  const send = async (key: string) => {
    const file = files[0];
    if (!file) throw new FormError(m.imp_missing_file());
    if (sent.current?.key !== key) {
      const uploadId = await importer.upload(unit, file).catch(() => {
        throw new FormError(m.imp_not_sent());
      });
      sent.current = {
        key,
        body: {
          uploadId,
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
    }
    return importer.submit(unit, key, sent.current.body);
  };
  return (
    <FormDialog
      title={m.imp_new()}
      description={m.imp_new_hint()}
      submit={m.imp_start()}
      send={send}
      onSaved={onSent}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.imp_kind()}>
            <Select
              value={kind}
              options={Object.entries(kindText).map(([value, label]) => ({
                value,
                label: label(),
              }))}
              onValueChange={(value) => {
                setKind(value as Import["kind"]);
                setFiles([]);
                changed();
              }}
            />
          </Field>
          <Template unit={unit} kind={kind} />
          <Field label={m.imp_file()}>
            <FileDrop
              files={files}
              onFiles={(next) => {
                setFiles(next);
                changed();
              }}
              maxBytes={maxBytes}
              multiple={false}
              accept={workbook ? ".xlsx" : ".xlsx,.csv"}
              hint={workbook ? m.imp_hint_workbook() : m.imp_hint_sheet()}
            />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.imp_source()}>
              <Select
                value={source}
                options={[
                  { value: "client_submission", label: m.imp_initial() },
                  { value: "correction", label: m.imp_correction() },
                ]}
                onValueChange={(value) => {
                  setSource(value as Import["source"]);
                  changed();
                }}
              />
            </Field>
            <Field label={m.imp_date()} error={errors.date}>
              <DatePicker
                name="date"
                value={date}
                max={today}
                required
                onChange={(next) => {
                  setDate(next);
                  changed();
                }}
              />
            </Field>
          </div>
        </>
      )}
    </FormDialog>
  );
}

function Template({ unit, kind }: { unit: string; kind: Import["kind"] }) {
  const { importer } = useRepositories();
  const template = useMutation({ mutationFn: () => importer.template(unit, kind) });
  return (
    <Notice
      title={template.isError ? m.imp_download_error() : m.imp_template_hint()}
      tone={template.isError ? "danger" : "info"}
      action={
        <Button type="button" loading={template.isPending} onClick={() => template.mutate()}>
          {m.imp_template()}
        </Button>
      }
    />
  );
}
