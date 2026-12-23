import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardBody } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Input } from "@cendekia/ui/components/input";
import { useState, type FormEvent } from "react";

import { useSaveActivation } from "../hooks/use-activations";
import { validPdf, type Activation } from "../model/evidence";

interface Props {
  correction?: Activation;
  onCancel: () => void;
  onSaved: () => void;
  onBusy: (busy: boolean) => void;
  onEdit: () => void;
  disabled: boolean;
}

export function ActivationForm({ correction, onCancel, onSaved, onBusy, onEdit, disabled }: Props) {
  const [files, setFiles] = useState<File[]>([]);
  const [attempted, setAttempted] = useState(false);
  const { save, saving, failure } = useSaveActivation();
  const invalid = (attempted || files.length > 0) && !validPdf(files);
  const [today] = useState(() => new Date());
  const offset = (days: number) => formatIsoDate(new Date(today.getTime() + days * 86400000));

  if (failure === m.console_denied()) return <p role="alert">{failure}</p>;
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setAttempted(true);
    const file = files[0];
    if (!file || !validPdf(files) || saving || disabled) return;
    const data = new FormData(event.currentTarget);
    const field = (key: string) => {
      const entry = data.get(key);
      return typeof entry === "string" ? entry.trim() : "";
    };
    if (!window.confirm(m.activation_confirm({ unit: field("unitId"), date: field("date") })))
      return;
    onBusy(true);
    const saved = await save(
      {
        unitId: field("unitId"),
        activatedOn: field("date"),
        ...(field("override") ? { overrideReason: field("override") } : {}),
        ...(correction ? { supersedes: correction.id, supersedeReason: field("reason") } : {}),
      },
      file,
    );
    onBusy(false);
    if (saved) onSaved();
  }

  return (
    <Card>
      <CardHeader title={correction ? m.activation_correction() : m.activation_new()} />
      <CardBody>
        <form onChange={onEdit} onSubmit={(event) => void submit(event)}>
          <fieldset className="grid min-w-0 gap-5" disabled={saving || disabled}>
            <Field label={m.activation_unit()}>
              <Input
                name="unitId"
                required
                readOnly={!!correction}
                defaultValue={correction?.unitId}
                pattern="[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}"
              />
            </Field>
            <Field label={m.activation_date()}>
              <DatePicker
                name="date"
                onChange={onEdit}
                required
                min={offset(-7)}
                max={offset(7)}
                defaultValue={offset(0)}
              />
            </Field>
            <div className="grid gap-2">
              <p className="text-sm font-medium">{m.activation_pdf()}</p>
              <FileDrop
                files={files}
                onFiles={(selected) => {
                  onEdit();
                  setFiles(selected);
                }}
                multiple={false}
                accept="application/pdf"
                hint={m.activation_pdf_hint()}
                disabled={saving || disabled}
              />
              {invalid && (
                <p role="alert" className="text-sm text-destructive-ink">
                  {m.activation_pdf_hint()}
                </p>
              )}
            </div>
            {correction && (
              <Field label={m.activation_reason()} hint={m.activation_reason_hint()}>
                <Input name="reason" minLength={20} maxLength={500} required />
              </Field>
            )}
            <Field label={m.activation_override()} hint={m.activation_reason_hint()} optional>
              <Input name="override" minLength={20} maxLength={500} />
            </Field>
            <p className="text-sm text-muted-foreground">{m.activation_pending()}</p>
            {failure && (
              <p role="alert" className="text-sm text-destructive-ink">
                {failure}
              </p>
            )}
            <div className="flex flex-wrap justify-end gap-2">
              {correction && (
                <Button variant="secondary" onClick={onCancel}>
                  {m.activation_cancel()}
                </Button>
              )}
              <Button type="submit" variant="primary" loading={saving}>
                {m.activation_save()}
              </Button>
            </div>
          </fieldset>
        </form>
      </CardBody>
    </Card>
  );
}
