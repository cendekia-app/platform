import type { FoundationPolicy } from "@cendekia/api-client/consolidation";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { formText } from "~/lib/form-text";

import { governanceApi } from "../hooks/governance-api";
import type { Governed } from "../model/reader";
import { PolicyView } from "./policy-view";

export type PolicyCan = { write: boolean; issue: boolean; confirm: boolean };

export type PolicyStep =
  | { kind: "write" }
  | { kind: "read" | "change" | "issue" | "withdraw"; id: string };

/** The text, a form or a question about one policy. Without a unit the reader is the board, which only reads. */
export function PolicyDialogs({
  step,
  can,
  data,
  unit,
  onStep,
  onDone,
  onClose,
}: {
  step: PolicyStep;
  can: PolicyCan;
  data: Governed<FoundationPolicy>;
  unit: string | undefined;
  onStep: (step: PolicyStep) => void;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const policy = "id" in step ? data.items.find(({ id }) => id === step.id) : undefined;
  if (policy && step.kind === "read")
    return (
      <PolicyView
        {...{ policy, unit, can, onDone, onClose }}
        viewer={data.viewer}
        onStep={(kind) => onStep({ kind, id: policy.id })}
      />
    );
  if (!unit) return null;
  if (step.kind === "write")
    return <PolicyForm {...{ unit, onDone, onClose }} today={data.today} />;
  if (!policy || step.kind === "read") return null;
  switch (step.kind) {
    case "change":
      return <PolicyForm {...{ unit, policy, onDone, onClose }} today={data.today} />;
    case "issue":
      return <IssueDialog {...{ unit, policy, onDone, onClose }} schools={data.schools} />;
    case "withdraw":
    default:
      return (
        <ReasonDialog
          title={policy.state === "draft" ? m.gov_policy_drop() : m.gov_policy_withdraw()}
          about={
            policy.state === "draft" ? m.gov_policy_drop_about() : m.gov_policy_withdraw_about()
          }
          action={policy.state === "draft" ? m.gov_policy_drop() : m.gov_policy_withdraw()}
          example={m.gov_policy_withdraw_example()}
          send={(reason) => governanceApi.withdrawPolicy(unit, policy, reason)}
          onDone={() => onDone(m.gov_policy_withdrawn())}
          onClose={onClose}
        />
      );
  }
}

function PolicyForm({
  unit,
  policy,
  today,
  onDone,
  onClose,
}: {
  unit: string;
  policy?: FoundationPolicy;
  today: string;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      wide
      title={policy ? m.gov_policy_change() : m.gov_policy_write()}
      description={m.gov_policy_write_about()}
      submit={m.gov_save_draft()}
      send={(key, form) => {
        const body = {
          title: formText(form, "title"),
          number: formText(form, "number"),
          startsOn: formText(form, "startsOn"),
          body: formText(form, "body"),
        };
        return policy
          ? governanceApi.changePolicy(unit, policy, body)
          : governanceApi.addPolicy(unit, key, body);
      }}
      onSaved={() => onDone(m.gov_policy_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.gov_policy_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={200}
              pattern=".*\S.*"
              defaultValue={policy?.title}
              placeholder={m.gov_policy_title_example()}
            />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.gov_policy_number()} hint={m.gov_optional()} error={errors.number}>
              <Input name="number" maxLength={100} defaultValue={policy?.number} />
            </Field>
            <Field label={m.gov_policy_starts()} error={errors.startsOn}>
              <DatePicker
                name="startsOn"
                required
                today={today}
                defaultValue={policy?.startsOn ?? today}
                onChange={changed}
              />
            </Field>
          </div>
          <Field label={m.gov_policy_body()} error={errors.body}>
            <Textarea
              name="body"
              required
              maxLength={20_000}
              className="min-h-48"
              defaultValue={policy?.body}
              placeholder={m.gov_policy_body_example()}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function IssueDialog({
  unit,
  policy,
  schools,
  onDone,
  onClose,
}: {
  unit: string;
  policy: FoundationPolicy;
  schools: Governed<FoundationPolicy>["schools"];
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState(() => schools.map(({ id }) => id));
  return (
    <FormDialog
      title={m.gov_policy_issue_title({ title: policy.title })}
      description={m.gov_policy_issue_about()}
      submit={m.gov_policy_issue()}
      send={() => {
        if (!picked.length) throw new FormError(m.gov_policy_issue_none());
        return governanceApi.issuePolicy(unit, policy, picked);
      }}
      onSaved={() => onDone(m.gov_policy_issued({ count: picked.length }))}
      onClose={onClose}
    >
      {(_, changed) => (
        <CheckList
          label={m.gov_policy_for()}
          options={schools.map(({ id, name }) => ({ value: id, label: name }))}
          value={picked}
          onChange={(next) => {
            changed();
            pick(next);
          }}
        />
      )}
    </FormDialog>
  );
}
