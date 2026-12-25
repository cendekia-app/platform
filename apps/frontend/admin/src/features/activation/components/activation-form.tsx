import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Notice } from "@cendekia/ui/components/notice";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { UnitField } from "~/components/record-fields";
import { Refusal } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

import { useSaveActivation } from "../hooks/use-activations";
import { validPdf, type Activation } from "../model/evidence";

/** Records the signed go-live of a school, or corrects the latest record with a new signed copy. */
export function ActivationForm({
  correction,
  onClose,
}: {
  correction?: Activation;
  onClose: () => void;
}) {
  const [files, setFiles] = useState<File[]>([]);
  const [today] = useState(() => new Date());
  const { nameOf } = useDirectory();
  const save = useSaveActivation();
  const offset = (days: number) => formatIsoDate(new Date(today.getTime() + days * 86_400_000));
  const unitOf = (form: FormData) => correction?.unitId ?? text(form, "unitId") ?? "";
  return (
    <FormDialog
      title={correction ? m.activation_correction() : m.activation_new()}
      description={m.activation_pending()}
      submit={m.activation_save()}
      saved={m.activation_saved()}
      onClose={onClose}
      confirm={(form) =>
        m.activation_confirm({
          unit: nameOf(unitOf(form)),
          date: formatDate(new Date(text(form, "date") ?? "")),
        })
      }
      send={async (form) => {
        const [file] = files;
        if (!file || !validPdf(files)) throw new Refusal(m.activation_pdf_hint());
        const override = text(form, "override");
        await save(
          {
            unitId: unitOf(form),
            activatedOn: text(form, "date") ?? "",
            ...(override ? { overrideReason: override } : {}),
            ...(correction
              ? { supersedes: correction.id, supersedeReason: text(form, "reason") }
              : {}),
          },
          file,
        );
      }}
    >
      {(errors) => (
        <>
          {correction ? (
            <Notice title={nameOf(correction.unitId)} />
          ) : (
            <UnitField error={errors.unitId} />
          )}
          <Field label={m.activation_date()} error={errors.date}>
            <DatePicker
              name="date"
              required
              min={offset(-7)}
              max={offset(7)}
              defaultValue={offset(0)}
            />
          </Field>
          <Field label={m.activation_pdf()}>
            <FileDrop
              files={files}
              onFiles={setFiles}
              multiple={false}
              accept="application/pdf"
              maxBytes={10 * 1024 * 1024}
              hint={m.activation_pdf_hint()}
            />
          </Field>
          {correction && (
            <Field
              label={m.activation_reason()}
              hint={m.activation_reason_hint()}
              error={errors.reason}
            >
              <Textarea name="reason" minLength={20} maxLength={500} required rows={3} />
            </Field>
          )}
          <Field
            label={m.activation_override()}
            hint={m.activation_reason_hint()}
            error={errors.override}
            optional
          >
            <Textarea name="override" minLength={20} maxLength={500} rows={3} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
