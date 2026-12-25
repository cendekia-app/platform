import { createIncident, type IncidentCreateSeverity } from "@cendekia/api-client/privacy";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { CheckField } from "~/components/check-field";
import { FormDialog, text } from "~/components/form-dialog";
import { moment, MomentField } from "~/components/moment-field";
import { ChoiceField, FoundationField } from "~/components/record-fields";
import { writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { labels, severities } from "~/lib/words";

/** Records an incident as it was found; the server works out which notices are due and by when. */
export function IncidentForm({ onClose }: { onClose: () => void }) {
  const [foundation, setFoundation] = useState("");
  const [units, setUnits] = useState<string[]>([]);
  return (
    <FormDialog
      title={m.console_incident_new()}
      description={m.console_incident_new_hint()}
      onClose={onClose}
      send={(form, key) => {
        const count = text(form, "affected");
        return createIncident(
          {
            foundationId: foundation,
            unitIds: units,
            severity: text(form, "severity") as IncidentCreateSeverity,
            detectedAt: moment(form, "detected"),
            processorAwareAt: moment(form, "aware"),
            summary: text(form, "summary") ?? "",
            affectedSubjectCount: count === undefined ? undefined : Number(count),
            publicNoticeRequired: form.has("publicNotice"),
          },
          writeOptions(key),
        );
      }}
    >
      {(errors) => (
        <>
          <FoundationField
            error={errors.foundationId}
            value={foundation}
            onValueChange={(id) => {
              setFoundation(id);
              setUnits([]);
            }}
          />
          {foundation && (
            <Units
              foundation={foundation}
              picked={units}
              onPick={setUnits}
              error={errors.unitIds}
            />
          )}
          <ChoiceField
            label={m.console_severity()}
            name="severity"
            words={labels(severities)}
            error={errors.severity}
          />
          <MomentField label={m.console_incident_detected()} name="detected" errors={errors} />
          <MomentField label={m.console_incident_aware()} name="aware" errors={errors} />
          <Field
            label={m.console_summary()}
            hint={m.console_incident_summary_hint()}
            error={errors.summary}
          >
            <Textarea name="summary" required minLength={10} maxLength={2000} rows={5} />
          </Field>
          <AffectedField error={errors.affected} />
          <CheckField name="publicNotice" label={m.console_incident_public()} />
        </>
      )}
    </FormDialog>
  );
}

export function AffectedField({ error, value }: { error?: string; value?: number }) {
  return (
    <Field label={m.console_incident_affected()} optional error={error}>
      <Input
        name="affected"
        inputMode="numeric"
        pattern="[0-9]{1,7}"
        title={m.console_whole_number()}
        defaultValue={value}
      />
    </Field>
  );
}

/** The schools whose data was touched; at least one. */
function Units({
  foundation,
  picked,
  onPick,
  error,
}: {
  foundation: string;
  picked: string[];
  onPick: (ids: string[]) => void;
  error?: string;
}) {
  const { units } = useDirectory();
  const own = units.filter((unit) => unit.foundationId === foundation);
  if (!own.length) return <Notice tone="warning" title={m.console_units_none()} />;
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="mb-1 text-sm font-medium">{m.console_incident_units()}</legend>
      {own.map((unit) => (
        <label
          key={unit.id}
          className="flex min-h-9 items-center gap-3 text-sm pointer-coarse:min-h-11"
        >
          <Checkbox
            name="unitIds"
            value={unit.id}
            required={!picked.length}
            checked={picked.includes(unit.id)}
            onCheckedChange={(on) =>
              onPick(on ? [...picked, unit.id] : picked.filter((id) => id !== unit.id))
            }
          />
          {unit.name}
        </label>
      ))}
      {error && !picked.length && (
        <p role="alert" className="text-sm text-destructive-ink">
          {m.console_pick_units()}
        </p>
      )}
    </fieldset>
  );
}
