import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { CheckCircleIcon } from "@heroicons/react/24/outline";
import { type ReactNode, useRef, useState } from "react";

import { isClientError } from "~/api/errors";

import { draftProblem } from "../model/policy-draft";
import { jakartaToday, policyLabel, schoolDay, valueText } from "../model/policy-text";
import type {
  Policy,
  PolicyChange,
  PolicyChangeCreate,
  PolicyValue,
  SettingsRepository,
} from "../model/settings-repository";
import { PolicyControl } from "./policy-control";
import { PolicyDiff } from "./policy-diff";

export type SheetTask =
  | { kind: "propose"; policy: Policy }
  | { kind: "reject"; change: PolicyChange }
  | { kind: "done"; title: string; change: PolicyChange };

/** The result screen of a money action: what changed, from when, who acts next (design principle 6). */
function Result({ change, title }: { change: PolicyChange; title: string }) {
  return (
    <div className="flex flex-col gap-4">
      <output className="flex items-center gap-3">
        <CheckCircleIcon className="size-8 shrink-0 text-success" aria-hidden />
        <span className="text-base font-semibold">{title}</span>
      </output>
      <PolicyDiff before={change.previousValue} after={change.value} />
      <p className="text-sm">
        {change.status === "proposed"
          ? m.policy_next_proposed({ date: schoolDay(change.effectiveFrom) })
          : change.status === "approved"
            ? m.policy_next_approved({ date: schoolDay(change.effectiveFrom) })
            : m.policy_next_unchanged()}
      </p>
    </div>
  );
}

function isUnknownOutcome(error: unknown) {
  return !isClientError(error);
}

export function PolicySheet({
  task,
  unit,
  settings,
  close,
  done,
  refresh,
}: {
  task: SheetTask;
  unit: string;
  settings: SettingsRepository;
  close: () => void;
  done: (title: string, change: PolicyChange) => void;
  refresh: () => Promise<unknown>;
}) {
  const today = jakartaToday();
  const policy = task.kind === "propose" ? task.policy : undefined;
  const [draft, setDraft] = useState<PolicyValue>(policy?.value ?? {});
  const [from, setFrom] = useState(today);
  const [reason, setReason] = useState("");
  const [note, setNote] = useState("");
  const [errors, setErrors] = useState<{ value?: string; from?: string; text?: string }>({});
  const [failure, setFailure] = useState("");
  const [unknown, setUnknown] = useState(false);
  const [busy, setBusy] = useState(false);
  const [asking, setAsking] = useState(false);
  // One key per submission: a retry after an unknown outcome sends the same key and the same body.
  const sent = useRef<{ key: string; body: PolicyChangeCreate }>(undefined);
  const body = useRef<HTMLDivElement>(null);

  const dirty =
    task.kind !== "done" &&
    (Boolean(reason || note) || (policy !== undefined && draft !== policy.value) || unknown);
  const leave = () => (dirty ? setAsking(true) : close());

  function focusProblem() {
    requestAnimationFrame(() =>
      body.current
        ?.querySelector<HTMLElement>(
          "[aria-invalid=true] input, [aria-invalid=true] button, [aria-invalid=true]",
        )
        ?.focus(),
    );
  }

  async function run(send: () => Promise<PolicyChange>, title: (c: PolicyChange) => string) {
    setBusy(true);
    setFailure("");
    try {
      const change = await send();
      sent.current = undefined;
      setUnknown(false);
      done(title(change), change);
      void refresh();
    } catch (error) {
      if (isUnknownOutcome(error)) {
        setUnknown(true);
        // A rejection has no key: the reloaded list says whether it went through.
        if (task.kind === "reject") void refresh();
      } else {
        sent.current = undefined;
        setUnknown(false);
        setFailure(error instanceof ApiError ? error.title : m.error_unexpected());
        void refresh();
      }
    } finally {
      setBusy(false);
    }
  }

  function submit() {
    if (busy) return;
    if (task.kind === "reject") {
      if (note.trim().length < 3) {
        setErrors({ text: m.policy_need_note() });
        focusProblem();
        return;
      }
      setErrors({});
      void run(
        () => settings.reject(unit, task.change.id, note.trim()),
        () => m.policy_done_rejected(),
      );
      return;
    }
    if (!policy) return;
    if (!sent.current) {
      const found = {
        value: draftProblem(policy, draft) ?? undefined,
        from: from < today ? m.policy_need_date() : undefined,
        text: reason.trim().length < 3 ? m.policy_need_reason() : undefined,
      };
      setErrors(found);
      if (found.value || found.from || found.text) {
        focusProblem();
        return;
      }
      sent.current = {
        key: crypto.randomUUID(),
        body: { key: policy.key, value: draft, effectiveFrom: from, reason: reason.trim() },
      };
    }
    const attempt = sent.current;
    void run(
      () => settings.propose(unit, attempt.body, attempt.key),
      (c) => (c.status === "proposed" ? m.policy_done_proposed() : m.policy_done_saved()),
    );
  }

  const title =
    task.kind === "done"
      ? policyLabel(task.change.key)
      : policyLabel(task.kind === "propose" ? task.policy.key : task.change.key);
  const primary = unknown
    ? m.policy_retry_send()
    : task.kind === "reject"
      ? m.policy_reject()
      : policy?.money
        ? m.policy_submit()
        : m.policy_save();
  const frozen = busy || unknown;

  let content: ReactNode;
  if (task.kind === "done") content = <Result change={task.change} title={task.title} />;
  else if (task.kind === "reject")
    content = (
      <>
        <PolicyDiff before={task.change.previousValue} after={task.change.value} />
        <Field label={m.policy_reject_note()} error={errors.text}>
          <Textarea
            rows={3}
            maxLength={500}
            value={note}
            disabled={frozen}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>
      </>
    );
  else
    content = (
      <>
        <p className="text-sm text-muted-foreground">
          {m.policy_now({ value: valueText(task.policy.value) })}
        </p>
        <PolicyControl
          policy={task.policy}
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
        {task.policy.money && <p className="text-sm">{m.policy_money_note()}</p>}
      </>
    );

  return (
    <>
      <Sheet
        open
        onOpenChange={(open) => {
          if (!open) leave();
        }}
      >
        <SheetContent>
          <SheetHeader>
            <SheetTitle>{title}</SheetTitle>
          </SheetHeader>
          <SheetBody ref={body} className="flex flex-col gap-4">
            {content}
            {unknown && (
              <p role="alert" className="rounded-md bg-warning-soft p-3 text-sm text-warning-ink">
                {task.kind === "reject" ? m.policy_unknown_decision() : m.policy_unknown()}
              </p>
            )}
            {failure && (
              <p role="alert" className="bg-danger-soft text-danger-ink rounded-md p-3 text-sm">
                {failure}
              </p>
            )}
          </SheetBody>
          <SheetFooter className="flex-col-reverse sm:flex-row">
            {task.kind === "done" ? (
              <Button variant="primary" className="w-full sm:w-auto" onClick={close}>
                {m.policy_done()}
              </Button>
            ) : (
              <>
                <Button variant="ghost" className="w-full sm:w-auto" onClick={leave}>
                  {m.settings_cancel()}
                </Button>
                <Button
                  variant="primary"
                  className="w-full sm:w-auto"
                  loading={busy}
                  onClick={submit}
                >
                  {primary}
                </Button>
              </>
            )}
          </SheetFooter>
        </SheetContent>
      </Sheet>
      <AlertDialog open={asking} onOpenChange={setAsking}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{m.policy_discard_title()}</AlertDialogTitle>
            <AlertDialogDescription>
              {unknown ? m.policy_discard_unknown() : m.policy_discard_body()}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel asChild>
              <Button>{m.policy_keep_editing()}</Button>
            </AlertDialogCancel>
            <AlertDialogAction asChild>
              <Button variant="danger" onClick={close}>
                {m.policy_discard()}
              </Button>
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
