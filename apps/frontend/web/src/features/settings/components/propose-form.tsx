import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { CheckIcon, PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";

import { hasValue } from "~/lib/has-value";

import { useSubmission } from "../hooks/use-submission";
import { draftProblem, type PolicyDraft } from "../model/policy-draft";
import { jakartaToday, policyLabel, valueText } from "../model/policy-text";
import type {
  Policy,
  PolicyChange,
  PolicyChangeCreate,
  SettingsRepository,
} from "../model/settings-repository";
import { PolicyControl } from "./policy-control";
import { PolicySheetFrame } from "./policy-sheet-frame";

const submitIcon = <PaperPlaneTiltIcon aria-hidden />;
const saveIcon = <CheckIcon aria-hidden />;

export interface ProposeFormProps {
  policy: Policy;
  unit: string;
  settings: SettingsRepository;
  close: () => void;
  done: (title: string, change: PolicyChange) => void;
  refresh: () => Promise<unknown>;
}

export function ProposeForm({ policy, unit, settings, close, done, refresh }: ProposeFormProps) {
  const today = jakartaToday();
  const [draft, setDraft] = useState<PolicyDraft>(policy.value);
  const [from, setFrom] = useState(today);
  const [reason, setReason] = useState("");
  const [errors, setErrors] = useState<{ value?: string; from?: string; text?: string }>({});
  // One key per submission: a retry after an unknown outcome sends the same key and the same body.
  const sent = useRef<{ key: string; body: PolicyChangeCreate }>(undefined);
  const { busy, failure, unknown, body, run, focusProblem } = useSubmission(refresh);
  const frozen = busy || unknown;

  function prepare() {
    const found = {
      value: draftProblem(policy, draft) ?? undefined,
      from: from < jakartaToday() ? m.policy_need_date() : undefined,
      text: reason.trim().length < 3 ? m.policy_need_reason() : undefined,
    };
    setErrors(found);
    if (found.value || found.from || found.text || !hasValue(draft)) {
      focusProblem();
      return undefined;
    }
    return {
      key: crypto.randomUUID(),
      body: { key: policy.key, value: draft, effectiveFrom: from, reason: reason.trim() },
    };
  }

  async function submit() {
    if (busy) return;
    sent.current ??= prepare();
    const attempt = sent.current;
    if (!attempt) return;
    const answered = await run(
      () => settings.propose(unit, attempt.body, attempt.key),
      (c) => done(c.status === "proposed" ? m.policy_done_proposed() : m.policy_done_saved(), c),
    );
    if (answered) sent.current = undefined;
  }

  const send = policy.money ? m.policy_submit() : m.policy_save();
  return (
    <PolicySheetFrame
      title={policyLabel(policy.key)}
      action={unknown ? m.policy_retry_send() : send}
      actionIcon={policy.money ? submitIcon : saveIcon}
      dirty={Boolean(reason) || draft !== policy.value || unknown}
      busy={busy}
      unknown={unknown ? m.policy_unknown() : ""}
      failure={failure}
      bodyRef={body}
      submit={() => void submit()}
      close={close}
    >
      <p className="text-sm text-muted-foreground">
        {m.policy_now({ value: valueText(policy.value, policy.key) })}
      </p>
      <PolicyControl
        policy={policy}
        draft={draft}
        onChange={(v) => {
          setDraft(v);
          setErrors((e) => ({ ...e, value: undefined }));
        }}
        error={errors.value}
        disabled={frozen}
      />
      <Field label={m.settings_from()} error={errors.from}>
        <DatePicker
          label={m.settings_from()}
          min={today}
          today={today}
          value={from}
          onChange={setFrom}
          invalid={Boolean(errors.from)}
          disabled={frozen}
        />
      </Field>
      <Field label={m.settings_reason()} error={errors.text}>
        <Textarea
          rows={3}
          maxLength={500}
          value={reason}
          disabled={frozen}
          onChange={(e) => setReason(e.target.value.replace(/\n/g, " "))}
        />
      </Field>
      {policy.money && <p className="text-sm">{m.policy_money_note()}</p>}
    </PolicySheetFrame>
  );
}
