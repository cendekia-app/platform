import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { XIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { useSubmission } from "../hooks/use-submission";
import { policyLabel } from "../model/policy-text";
import type { PolicyChange, SettingsRepository } from "../model/settings-repository";
import { PolicyDiff } from "./policy-diff";
import { PolicySheetFrame } from "./policy-sheet-frame";

const rejectIcon = <XIcon aria-hidden />;

export interface RejectFormProps {
  change: PolicyChange;
  unit: string;
  settings: SettingsRepository;
  close: () => void;
  done: (title: string, change: PolicyChange) => void;
  refresh: () => Promise<unknown>;
}

export function RejectForm({ change, unit, settings, close, done, refresh }: RejectFormProps) {
  const [note, setNote] = useState("");
  const [problem, setProblem] = useState<string>();
  const { busy, failure, unknown, body, run, focusProblem } = useSubmission(refresh);

  async function submit() {
    if (busy) return;
    if (note.trim().length < 3) {
      setProblem(m.policy_need_note());
      focusProblem();
      return;
    }
    setProblem(undefined);
    const answered = await run(
      () => settings.reject(unit, change.id, note.trim()),
      (c) => done(m.policy_done_rejected(), c),
    );
    // A rejection has no key: the reloaded list says whether it went through.
    if (!answered) void refresh();
  }

  return (
    <PolicySheetFrame
      title={policyLabel(change.key)}
      action={unknown ? m.policy_retry_send() : m.policy_reject()}
      actionIcon={rejectIcon}
      dirty={Boolean(note) || unknown}
      busy={busy}
      unknown={unknown ? m.policy_unknown_decision() : ""}
      failure={failure}
      bodyRef={body}
      submit={() => void submit()}
      close={close}
    >
      <PolicyDiff policy={change.key} before={change.previousValue} after={change.value} />
      <Field label={m.policy_reject_note()} error={problem}>
        <Textarea
          rows={3}
          maxLength={500}
          value={note}
          disabled={busy || unknown}
          onChange={(e) => setNote(e.target.value)}
        />
      </Field>
    </PolicySheetFrame>
  );
}
