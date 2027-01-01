import {
  type AidRecord,
  AidProposalDecision,
  AidProposalSource,
} from "@cendekia/api-client/affairs";
import {
  createAidRecordBodyPeriodMax,
  createAidRecordBodyGroundMax,
} from "@cendekia/contracts/affairs";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useForm, useStore } from "@tanstack/react-form";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { useRepositories } from "~/providers/repositories";

import { keys } from "../hooks/affairs-api";
import { outsideAge, sources } from "../model/aid";
import { aidSubmission, initialAid } from "../model/aid-form";
import { PupilField } from "./pupil-fields";

const decisions = {
  pending: m.aff_aid_pending,
  awarded: m.aff_aid_awarded,
  declined: m.aff_aid_declined,
};

/** Records a proposal, or what has been reported about it since. */
export function AidSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: AidRecord;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { affairs } = useRepositories();
  const [today] = useState(() => formatIsoDate(new Date()));
  const fields = useForm({ defaultValues: initialAid(one, today) });
  const { studentId, source, proposedOn, decision, amount } = useStore(
    fields.store,
    (state) => state.values,
  );
  return (
    <FormDialog
      title={one ? m.aff_aid_edit({ name: one.name || m.aff_gone() }) : m.aff_aid_add()}
      submit={one ? m.aff_aid_save() : m.aff_aid_save_proposal()}
      send={async (key, form) => {
        const body = aidSubmission(form, fields.state.values, one);
        return body.one
          ? affairs.saveAid(unit, body.one, body.progress)
          : affairs.addAid(unit, key, body.proposal);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!one && (
            <>
              <PupilField
                unit={unit}
                onChange={(id) => {
                  changed();
                  fields.setFieldValue("studentId", id);
                }}
              />
              <div className="grid gap-5 sm:grid-cols-2">
                <Field label={m.aff_aid_source()}>
                  <Select
                    value={source}
                    options={Object.values(AidProposalSource).map((value) => ({
                      value,
                      label: sources[value](),
                    }))}
                    onValueChange={(value) => {
                      changed();
                      fields.setFieldValue(
                        "source",
                        Object.values(AidProposalSource).find((known) => known === value) ?? source,
                      );
                    }}
                  />
                </Field>
                <Field label={m.aff_aid_period()} error={errors.period}>
                  <Input
                    name="period"
                    required
                    maxLength={createAidRecordBodyPeriodMax}
                    pattern=".*\S.*"
                    placeholder={today.slice(0, 4)}
                  />
                </Field>
              </div>
            </>
          )}
          {source === "kemendikdasmen" && decision === "pending" && studentId && (
            <Eligibility key={studentId} {...{ unit, studentId, proposedOn }} />
          )}
          <Field label={m.aff_aid_ground()} hint={m.aff_aid_ground_hint()} error={errors.ground}>
            <Input
              name="ground"
              required
              maxLength={createAidRecordBodyGroundMax}
              pattern=".*\S.*"
              defaultValue={one?.ground}
            />
          </Field>
          <Milestones
            {...{
              one,
              today,
              proposedOn,
              setProposed: (day) => fields.setFieldValue("proposedOn", day),
              decision,
              setDecision: (next) => fields.setFieldValue("decision", next),
              amount,
              setAmount: (next) => fields.setFieldValue("amount", next),
              errors,
              changed,
            }}
          />
        </>
      )}
    </FormDialog>
  );
}

function Milestones({
  one,
  today,
  proposedOn,
  setProposed,
  decision,
  setDecision,
  amount,
  setAmount,
  errors,
  changed,
}: {
  one: AidRecord | undefined;
  today: string;
  proposedOn: string;
  setProposed: (value: string) => void;
  decision: AidRecord["decision"];
  setDecision: (value: AidRecord["decision"]) => void;
  amount: number;
  setAmount: (value: number) => void;
  errors: FormErrors;
  changed: () => void;
}) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label={m.aff_aid_proposed_on()} error={errors.proposedOn}>
        <DatePicker
          name="proposedOn"
          required
          max={today}
          value={proposedOn}
          onChange={(on) => {
            changed();
            setProposed(on);
          }}
        />
      </Field>
      <Field label={m.aff_aid_decision()}>
        <Select
          value={decision}
          options={Object.values(AidProposalDecision).map((value) => ({
            value,
            label: decisions[value](),
          }))}
          onValueChange={(value) => {
            changed();
            setDecision(
              Object.values(AidProposalDecision).find((known) => known === value) ?? decision,
            );
          }}
        />
      </Field>
      {decision !== "pending" && (
        <Field label={m.aff_aid_decided_on()} error={errors.decidedOn}>
          <DatePicker
            name="decidedOn"
            required
            max={today}
            defaultValue={one?.decidedOn}
            onChange={changed}
          />
        </Field>
      )}
      {decision === "awarded" && (
        <Field label={m.aff_aid_amount()} hint={m.aff_aid_amount_hint()} error={errors.amount}>
          <RupiahInput
            value={amount}
            onValueChange={(value) => {
              changed();
              setAmount(value);
            }}
          />
        </Field>
      )}
      <Field label={m.aff_aid_active_on()} error={errors.activeOn}>
        <DatePicker
          name="activeOn"
          clearable
          max={today}
          defaultValue={one?.activeOn}
          onChange={changed}
        />
      </Field>
      {decision === "awarded" && (
        <Field label={m.aff_aid_received_on()} error={errors.receivedOn}>
          <DatePicker
            name="receivedOn"
            clearable
            max={today}
            defaultValue={one?.receivedOn}
            onChange={changed}
          />
        </Field>
      )}
    </div>
  );
}

/**
 * Warns where Permendikdasmen 11/2026 article 9 may not be met. It refuses nothing and keeps no answer: the birth date
 * and status come from the pupil's biodata, and what Cendekia does not hold the person confirms.
 */
function Eligibility({
  unit,
  studentId,
  proposedOn,
}: {
  unit: string;
  studentId: string;
  proposedOn: string;
}) {
  const { affairs } = useRepositories();
  const [citizen, setCitizen] = useState(false);
  const [dapodik, setDapodik] = useState(false);
  const { data, isError } = useQuery({
    queryKey: keys.biodata(unit, studentId),
    queryFn: () => affairs.biodata(unit, studentId),
    gcTime: 0,
  });
  const warnings = [
    data && outsideAge(data.birthDate, proposedOn) && m.aff_aid_warn_age(),
    data && data.status !== "active" && m.aff_aid_warn_status(),
    isError && m.aff_aid_warn_unread(),
    !citizen && m.aff_aid_warn_citizen(),
    !dapodik && m.aff_aid_warn_dapodik(),
  ].filter((text) => typeof text === "string");
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="text-sm font-medium">{m.aff_aid_terms()}</legend>
      <Check label={m.aff_aid_citizen()} checked={citizen} onChange={setCitizen} />
      <Check label={m.aff_aid_dapodik()} checked={dapodik} onChange={setDapodik} />
      {warnings.length > 0 && (
        <output className="flex flex-col gap-1 text-sm text-warning-ink">
          {warnings.map((text) => (
            <span key={text}>{text}</span>
          ))}
          <span>{m.aff_aid_warn_source()}</span>
        </output>
      )}
    </fieldset>
  );
}
