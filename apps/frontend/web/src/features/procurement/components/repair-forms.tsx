import type { ProcurementStaff, RepairJob } from "@cendekia/api-client/procurement";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { ImagePicker } from "@cendekia/ui/components/image-picker";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { photoText } from "~/lib/form-photo";
import { formText } from "~/lib/form-text";

import { dateValue } from "../model/fields";
import { type ActionProps, DateField, TextField } from "./controls";

function Location({ errors, planned = false }: { errors: FormErrors; planned?: boolean }) {
  return (
    <>
      <TextField name="place" label={m.fac_place()} example={m.fac_example()} errors={errors} />
      <TextField
        name="issue"
        label={planned ? m.fac_task() : m.fac_issue()}
        max={240}
        errors={errors}
      />
    </>
  );
}

function Choice({
  name,
  label,
  initial = false,
  onCheck,
}: {
  name: string;
  label: string;
  initial?: boolean;
  onCheck?: (v: boolean) => void;
}) {
  return (
    <label className="flex min-h-11 items-center gap-3 text-sm font-medium">
      <Checkbox
        name={name}
        defaultChecked={initial}
        onCheckedChange={(v) => onCheck?.(v === true)}
      />
      {label}
    </label>
  );
}

async function encode(file: File) {
  const value = await photoText(file, 1200);
  if (value.length > 699052) throw new FormError(m.fac_photo_big());
  return value;
}

function Picture({
  file,
  set,
  required = false,
}: {
  file: File | undefined;
  set: (file: File | undefined) => void;
  required?: boolean;
}) {
  return (
    <ImagePicker
      value={file}
      alt={required ? m.fac_after() : m.fac_before()}
      action={file ? m.fac_replace_photo() : m.fac_add_photo()}
      hint={required ? m.fac_photo_hint() : m.fac_photo_optional()}
      onPick={set}
      onRemove={() => set(undefined)}
    />
  );
}

export function ReportForm({ api, done, close }: ActionProps) {
  const [danger, set] = useState(false);
  const [file, choose] = useState<File>();
  return (
    <FormDialog
      title={m.fac_report()}
      submit={m.fac_send()}
      onSaved={() => done(m.fac_submitted())}
      onClose={close}
      send={async (key, form) =>
        api.reportRepair(key, {
          place: formText(form, "place"),
          issue: formText(form, "issue"),
          danger,
          photo: file ? await encode(file) : undefined,
        })
      }
    >
      {(errors, changed) => (
        <>
          <Location errors={errors} />
          <div>
            <Choice label={m.fac_danger()} name="danger" onCheck={set} />
            {danger && (
              <p role="alert" className="text-sm font-medium text-destructive-ink">
                {m.fac_warning()}
              </p>
            )}
          </div>
          <Picture
            file={file}
            set={(value) => {
              changed();
              choose(value);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}

export function CompletionForm({ api, done, close, job }: ActionProps & { job: RepairJob }) {
  const [file, choose] = useState<File>();
  return (
    <FormDialog
      title={m.fac_close()}
      description={job.place + ", " + job.issue}
      submit={m.fac_close()}
      onSaved={() => done(m.fac_complete_saved())}
      onClose={close}
      send={async (key, form) => {
        const safe = form.has("safe");
        if (job.danger && !safe) throw new FormError(m.fac_safe_needed());
        if (!file) throw new FormError(m.fac_photo_required());
        return api.closeRepair(key, job, {
          result: formText(form, "result"),
          safe,
          photo: await encode(file),
        });
      }}
    >
      {(errors, changed) => (
        <>
          <TextField name="result" label={m.fac_result()} max={240} errors={errors} />
          {job.danger && <Choice label={m.fac_safe()} name="safe" />}
          <Picture
            required
            file={file}
            set={(value) => {
              changed();
              choose(value);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}

export function AssignmentForm({
  api,
  done,
  close,
  today,
  job,
  staff,
}: ActionProps & { job?: RepairJob; staff: ProcurementStaff[] }) {
  const title = job ? (job.assignment ? m.fac_reassign() : m.fac_assign()) : m.fac_plan();
  return (
    <FormDialog
      title={title}
      description={job ? job.place + ", " + job.issue : undefined}
      submit={job ? m.fac_change() : m.fac_plan()}
      onSaved={() => done(job ? m.fac_assigned_saved() : m.fac_plan_saved())}
      onClose={close}
      send={(key, form) => {
        const workerId = formText(form, "workerId");
        const due = dateValue(form, "due");
        if (!workerId) throw new FormError(m.fac_choose_worker());
        if (due < today) throw new FormError(m.fac_date_error());
        return job
          ? api.assignRepair(key, job, { workerId, due, urgent: form.has("urgent") })
          : api.planMaintenance(key, {
              workerId,
              due,
              place: formText(form, "place"),
              issue: formText(form, "issue"),
            });
      }}
    >
      {(errors) => (
        <>
          {!job && <Location planned errors={errors} />}
          <Field label={m.fac_worker()} error={errors.workerId}>
            <SearchSelect
              name="workerId"
              required
              defaultValue={job?.assignment?.workerId}
              options={staff.map((p) => ({ label: p.name, value: p.id }))}
            />
          </Field>
          <DateField
            name="due"
            label={job ? m.fac_deadline() : m.fac_date()}
            errors={errors}
            initial={job?.assignment?.due ?? (job ? today : "")}
          />
          {job && !job.danger && (
            <Choice name="urgent" label={m.fac_soon()} initial={job.assignment?.urgent} />
          )}
        </>
      )}
    </FormDialog>
  );
}
