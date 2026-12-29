import { createOnboardingGrant } from "@cendekia/api-client/access";
import { moveUnit, type Institution, type UnitSummary } from "@cendekia/api-client/org";
import { levelInfo } from "@cendekia/core/organization";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Tag } from "@cendekia/ui/components/tag";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { matchOptions, writeOptions } from "~/lib/console-api";

import { UnitForm } from "./unit-form";

const zones = {
  "Asia/Jakarta": m.console_zone_wib,
  "Asia/Makassar": m.console_zone_wita,
  "Asia/Jayapura": m.console_zone_wit,
};

/** One school as the console knows it: identity only, never its students or money. */
export function UnitSheet({
  unit,
  institutions,
  onClose,
}: {
  unit: UnitSummary;
  institutions: Institution[];
  onClose: () => void;
}) {
  const [step, setStep] = useState<"edit" | "move" | "grant">();
  const close = () => setStep(undefined);
  const others = institutions.filter((item) => item.id !== unit.institutionId);
  const home = institutions.find((item) => item.id === unit.institutionId);
  return (
    <DetailSheet
      title={unit.name}
      status={<Tag>{levelInfo(unit.level).label}</Tag>}
      onClose={onClose}
      actions={
        <>
          {others.length > 0 && (
            <Button variant="ghost" onClick={() => setStep("move")}>
              {m.console_unit_move()}
            </Button>
          )}
          <Button variant="primary" onClick={() => setStep("edit")}>
            {m.console_unit_edit()}
          </Button>
        </>
      }
    >
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_institution(), value: home?.name ?? "–" },
          { label: "NPSN", value: unit.npsn ?? "–" },
          { label: "NSM", value: unit.nsm ?? "–" },
          { label: m.console_zone(), value: zones[unit.timeZone]() },
        ]}
      />
      <Section
        title={m.console_grant()}
        action={
          <Button size="sm" onClick={() => setStep("grant")}>
            {m.console_grant_give()}
          </Button>
        }
      >
        <p className="text-sm text-muted-foreground">{m.console_grant_note()}</p>
      </Section>
      {step === "edit" && <UnitForm institution={unit.institutionId} unit={unit} onClose={close} />}
      {step === "move" && (
        <FormDialog
          title={m.console_unit_move()}
          description={m.console_unit_move_hint()}
          onClose={close}
          send={(form) =>
            moveUnit(
              unit.id,
              { institutionId: text(form, "institutionId") ?? "" },
              matchOptions(unit.version),
            )
          }
        >
          {(errors) => (
            <Field label={m.console_institution()} error={errors.institutionId}>
              <Select
                name="institutionId"
                required
                placeholder={m.group_prompt()}
                options={others.map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
          )}
        </FormDialog>
      )}
      {step === "grant" && <GrantForm unit={unit} onClose={close} />}
    </DetailSheet>
  );
}

/** Lets the team set up a school that has no staff yet; the server refuses once it has an operator or principal. */
function GrantForm({ unit, onClose }: { unit: UnitSummary; onClose: () => void }) {
  return (
    <FormDialog
      title={m.console_grant_give()}
      description={m.console_grant_note()}
      onClose={onClose}
      send={(form, key) =>
        createOnboardingGrant(
          unit.id,
          { days: Number(text(form, "days")), reason: text(form, "reason") ?? "" },
          writeOptions(key),
        )
      }
    >
      {(errors) => (
        <>
          <Field
            label={m.console_grant_days()}
            hint={m.console_grant_days_hint()}
            error={errors.days}
          >
            <Input
              name="days"
              required
              inputMode="numeric"
              pattern="[1-9]|1[0-4]"
              title={m.console_grant_days_hint()}
              defaultValue={7}
              className="max-w-24"
            />
          </Field>
          <Field label={m.prepaid_reason()} hint={m.console_reason_hint()} error={errors.reason}>
            <Textarea name="reason" required minLength={5} maxLength={500} rows={3} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
