import {
  createFeatureFlagValue,
  listFeatureFlagChanges,
  removeFeatureFlagValue,
  updateFeatureFlagValue,
  type FeatureFlag,
  type FeatureFlagChange,
  type FeatureFlagValue,
} from "@cendekia/api-client/entitlement";
import { formatDate, formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { CheckField } from "~/components/check-field";
import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { UnitField } from "~/components/record-fields";
import { matchOptions, ok, readOptions, writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { switched } from "~/lib/words";

type Change =
  | { kind: "everyone" }
  | { kind: "school"; value?: FeatureFlagValue }
  | { kind: "remove"; value: FeatureFlagValue };

/** One feature: whether it is on for everyone, the schools that differ, and who changed it and why. */
export function FlagSheet({
  flag,
  values,
  onClose,
}: {
  flag: FeatureFlag;
  values: FeatureFlagValue[];
  onClose: () => void;
}) {
  const [change, setChange] = useState<Change>();
  const { nameOf } = useDirectory();
  const everyone = values.find((value) => !value.unitId);
  const on = flag.globalEnabled ?? flag.defaultEnabled;
  const schools = values.filter((value) => value.unitId);
  return (
    <DetailSheet
      title={flag.description}
      status={<Badge tone={on ? "success" : "neutral"}>{switched(on)}</Badge>}
      onClose={onClose}
      actions={
        <Button variant="primary" onClick={() => setChange({ kind: "everyone" })}>
          {on ? m.console_flag_off_all() : m.console_flag_on_all()}
        </Button>
      }
    >
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_code(), value: flag.key },
          { label: m.console_module(), value: flag.module },
          { label: m.console_flag_default(), value: switched(flag.defaultEnabled) },
          { label: m.console_flag_remove(), value: formatDate(new Date(flag.removeBy)) },
        ]}
      />
      <Section
        title={m.console_flag_schools()}
        action={
          <Button size="sm" onClick={() => setChange({ kind: "school" })}>
            {m.console_flag_school_add()}
          </Button>
        }
      >
        {schools.length ? (
          <ul className="divide-y text-sm">
            {schools.map((value) => (
              <li key={value.id} className="flex flex-wrap items-center gap-2 py-2.5">
                <span className="min-w-0 flex-1 truncate">{nameOf(value.unitId ?? "")}</span>
                <Badge tone={value.enabled ? "success" : "neutral"}>{switched(value)}</Badge>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setChange({ kind: "school", value })}
                >
                  {value.enabled ? m.console_turn_off() : m.console_turn_on()}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setChange({ kind: "remove", value })}
                >
                  {m.console_flag_follow()}
                </Button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{m.console_flag_schools_none()}</p>
        )}
      </Section>
      <History flag={flag} />
      {change && (
        <ChangeForm
          flag={flag}
          change={change}
          everyone={everyone}
          on={on}
          onClose={() => setChange(undefined)}
        />
      )}
    </DetailSheet>
  );
}

function ChangeForm({
  flag,
  change,
  everyone,
  on,
  onClose,
}: {
  flag: FeatureFlag;
  change: Change;
  everyone?: FeatureFlagValue;
  on: boolean;
  onClose: () => void;
}) {
  const { nameOf } = useDirectory();
  const value = change.kind === "everyone" ? everyone : change.value;
  const picking = change.kind === "school" && !value;
  const title =
    change.kind === "everyone"
      ? on
        ? m.console_flag_off_all()
        : m.console_flag_on_all()
      : change.kind === "remove"
        ? m.console_flag_follow()
        : value?.enabled
          ? m.console_turn_off()
          : value
            ? m.console_turn_on()
            : m.console_flag_school_add();
  return (
    <FormDialog
      title={title}
      description={value?.unitId ? nameOf(value.unitId) : flag.description}
      submit={title}
      onClose={onClose}
      send={(form, key) => {
        const reason = text(form, "reason") ?? "";
        if (change.kind === "remove")
          return removeFeatureFlagValue(change.value.id, { reason }, readOptions);
        const enabled = picking
          ? form.has("enabled")
          : !(change.kind === "everyone" ? on : value?.enabled);
        return value
          ? updateFeatureFlagValue(value.id, { enabled, reason }, matchOptions(value.version))
          : createFeatureFlagValue(
              { key: flag.key, enabled, reason, unitId: text(form, "unitId") },
              writeOptions(key),
            );
      }}
    >
      {(errors) => (
        <>
          {picking && (
            <>
              <UnitField error={errors.unitId} />
              <CheckField name="enabled" label={m.console_flag_school_on()} defaultChecked />
            </>
          )}
          <Field label={m.prepaid_reason()} hint={m.console_reason_hint()} error={errors.reason}>
            <Textarea name="reason" required minLength={3} maxLength={500} rows={3} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function History({ flag }: { flag: FeatureFlag }) {
  const { nameOf } = useDirectory();
  const changes = useQuery({
    queryKey: ["flag-changes", flag.key],
    queryFn: () => ok(listFeatureFlagChanges({ key: flag.key, limit: 10 }, readOptions)),
  });
  const rows: FeatureFlagChange[] = changes.data?.items ?? [];
  if (!rows.length) return null;
  return (
    <Section title={m.console_history()}>
      <ul className="divide-y text-sm">
        {rows.map((row) => (
          <li key={row.id} className="grid gap-0.5 py-2.5">
            <span className="font-medium">
              {row.unitId ? nameOf(row.unitId) : m.console_flag_everyone()} ·{" "}
              {row.newEnabled === undefined ? m.console_flag_follow() : switched(row.newEnabled)}
            </span>
            <span className="wrap-anywhere text-muted-foreground">{row.reason}</span>
            <span className="text-xs text-muted-foreground tabular">
              {formatDateTime(new Date(row.changedAt))}
            </span>
          </li>
        ))}
      </ul>
    </Section>
  );
}
