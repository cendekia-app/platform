import {
  proposeFeeAuthority,
  type FeeAuthority,
  type FeeAuthorityRequest,
  type UnitSummary,
} from "@cendekia/api-client/org";
import {
  proposeFeeAuthorityBodyDecreeNumberMax,
  proposeFeeAuthorityBodyIssuerMax,
  proposeFeeAuthorityBodyIssuerMin,
  proposeFeeAuthorityBodyJurisdictionMax,
  proposeFeeAuthorityBodyJurisdictionMin,
} from "@cendekia/contracts/org";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { CheckField } from "~/components/check-field";
import { FormDialog, text, type FormErrors } from "~/components/form-dialog";
import { Refusal, writeOptions } from "~/lib/console-api";

import { feeKinds, type FeeKind } from "../model";

const madrasah = new Set(["ra", "mi", "mts", "ma", "mak"]);

const on = (form: FormData, name: string) => form.get(name) !== null;

/** Copies a signed decree into the console. Another member of staff checks it against the paper before it applies. */
export function RuleForm({
  unit,
  last,
  onClose,
}: {
  unit: UnitSummary;
  /** The rule before this one, whose choices are usually kept for the next year. */
  last: FeeAuthority | undefined;
  onClose: () => void;
}) {
  const [ownership, setOwnership] = useState<FeeAuthorityRequest["ownership"]>(
    last?.ownership ?? "private",
  );
  const [from, setFrom] = useState("");
  const [through, setThrough] = useState("");
  const open = ownership === "private";
  return (
    <FormDialog
      title={m.console_fee_rule_new()}
      description={m.console_fee_rule_new_hint({ unit: unit.name })}
      submit={m.console_fee_rule_send()}
      saved={m.console_fee_rule_sent()}
      onClose={onClose}
      send={async (form, key) => {
        const kinds = open ? (form.getAll("kinds") as FeeKind[]) : [];
        const reliefApproved = open && on(form, "relief");
        const custodyApproved = on(form, "custody");
        const openingApproved = open && on(form, "opening");
        if (through < from) throw new Refusal(m.console_fee_rule_dates());
        if (kinds.length > 0 && !reliefApproved)
          throw new Refusal(m.console_fee_rule_needs_relief());
        if (openingApproved && !custodyApproved)
          throw new Refusal(m.console_fee_rule_needs_custody());
        await proposeFeeAuthority(
          unit.id,
          {
            ownership,
            educationStream: madrasah.has(unit.level) ? "madrasah" : "sekolah",
            allowedFeeKinds: kinds,
            acceptVoluntary: on(form, "voluntary"),
            reliefApproved,
            custodyApproved,
            openingApproved,
            validFrom: from,
            validThrough: through,
            issuer: text(form, "issuer") ?? "",
            decreeNumber: text(form, "decree") ?? "",
            decreedOn: text(form, "decreedOn") ?? "",
            jurisdiction: text(form, "office") ?? "",
          },
          writeOptions(key),
        );
      }}
    >
      {(errors) => (
        <>
          <div className="flex flex-col gap-1.5">
            <span className="text-sm font-medium">{m.console_fee_rule_ownership()}</span>
            <Segmented
              fill
              label={m.console_fee_rule_ownership()}
              value={ownership}
              onChange={setOwnership}
              options={[
                { value: "private", label: m.console_fee_rule_private() },
                { value: "public", label: m.console_fee_rule_public() },
              ]}
            />
            {!open && (
              <p className="text-sm text-muted-foreground">{m.console_fee_rule_public_note()}</p>
            )}
          </div>
          {open && (
            <fieldset className="flex flex-col">
              <legend className="mb-1 text-sm font-medium">{m.console_fee_rule_kinds()}</legend>
              {(Object.keys(feeKinds) as FeeKind[]).map((kind) => (
                <CheckField
                  key={kind}
                  name="kinds"
                  value={kind}
                  label={feeKinds[kind]()}
                  defaultChecked={last?.allowedFeeKinds.includes(kind)}
                />
              ))}
            </fieldset>
          )}
          <TermChecks last={last} open={open} />
          <div className="grid gap-4 sm:grid-cols-2 sm:gap-3">
            <Field label={m.console_fee_rule_from()} error={errors.from}>
              <DatePicker name="from" required value={from} onChange={setFrom} />
            </Field>
            <Field label={m.console_fee_rule_until()} error={errors.through}>
              <DatePicker
                name="through"
                required
                min={from || undefined}
                value={through}
                onChange={setThrough}
              />
            </Field>
          </div>
          <DecreeFields last={last} errors={errors} />
        </>
      )}
    </FormDialog>
  );
}

/** What the foundation agreed to; a public school has no relief or opening balances to agree on. */
function TermChecks({ last, open }: { last: FeeAuthority | undefined; open: boolean }) {
  return (
    <fieldset className="flex flex-col">
      <legend className="mb-1 text-sm font-medium">{m.console_fee_rule_terms()}</legend>
      {open && (
        <CheckField
          name="relief"
          label={m.console_fee_rule_relief_check()}
          defaultChecked={last?.reliefApproved}
        />
      )}
      <CheckField
        name="custody"
        label={m.console_fee_rule_custody_check()}
        defaultChecked={last?.custodyApproved}
      />
      <CheckField
        name="voluntary"
        label={m.console_fee_rule_voluntary_check()}
        defaultChecked={last?.acceptVoluntary}
      />
      {open && <CheckField name="opening" label={m.console_fee_rule_opening_check()} />}
    </fieldset>
  );
}

/** The paper the rule rests on. */
function DecreeFields({ last, errors }: { last: FeeAuthority | undefined; errors: FormErrors }) {
  return (
    <>
      <Field label={m.console_fee_rule_decree()} error={errors.decree}>
        <Input
          name="decree"
          required
          maxLength={proposeFeeAuthorityBodyDecreeNumberMax}
          placeholder="012/SK/2026"
        />
      </Field>
      <Field label={m.console_fee_rule_decreed_on()} error={errors.decreedOn}>
        <DatePicker name="decreedOn" required />
      </Field>
      <Field
        label={m.console_fee_rule_issuer()}
        hint={m.console_fee_rule_issuer_hint()}
        error={errors.issuer}
      >
        <Input
          name="issuer"
          required
          defaultValue={last?.issuer}
          minLength={proposeFeeAuthorityBodyIssuerMin}
          maxLength={proposeFeeAuthorityBodyIssuerMax}
        />
      </Field>
      <Field
        label={m.console_fee_rule_office()}
        hint={m.console_fee_rule_office_hint()}
        error={errors.office}
      >
        <Input
          name="office"
          required
          defaultValue={last?.jurisdiction}
          minLength={proposeFeeAuthorityBodyJurisdictionMin}
          maxLength={proposeFeeAuthorityBodyJurisdictionMax}
        />
      </Field>
    </>
  );
}
