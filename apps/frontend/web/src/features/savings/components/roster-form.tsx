import type { CollectiveDeposit, DepositSuggestionList } from "@cendekia/api-client/finance";
import { formatRupiah, formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { errorMessage } from "~/api/errors";
import {
  draftScope,
  isDraftCurrent,
  newDraft,
  readDraft,
  saveDraft,
  type Draft,
} from "~/lib/deposit-draft";
import { ignoreHeldEnter } from "~/lib/held-enter";
import { sumRupiah } from "~/lib/rupiah";

import { useCollectiveDeposit } from "../hooks/use-collective-deposit";
import { depositFormSchema } from "../model/deposit";
import { isKnownRefusal } from "../model/deposit-outcome";
import { captureIdentity } from "../model/deposit-receipt";
import type { SavingsAccountOption } from "../model/savings-repository";
import { amountError, parseAmount } from "./deposit-form";
import { DepositReceipt } from "./deposit-receipt";

type RosterProps = {
  user: string;
  unit: string;
  group: string;
  className: string | null;
  accounts: readonly SavingsAccountOption[];
  roster: DepositSuggestionList;
};

function useRosterDraft({ user, unit, group, accounts, roster }: RosterProps) {
  const scope = draftScope(user, unit, group);
  const [draft, setDraft] = useState(() => readDraft(scope));
  const [invalid, setInvalid] = useState<Record<string, string>>({});
  const [review, setReview] = useState(false);
  const [reason, setReason] = useState("");
  const [failed, setFailed] = useState(false);
  const [cleared, setCleared] = useState(false);
  const [receipt, setReceipt] = useState<CollectiveDeposit | null>(null);
  const sending = useRef(false);
  const { mutateAsync, isPending } = useCollectiveDeposit();
  const students = roster.items.filter(
    (s) => s.accountStatus === "active" && accounts.some((a) => a.id === s.accountId),
  );
  const lines =
    draft?.lines ??
    students.map((s) => ({
      accountId: s.accountId,
      amount: cleared || s.depositedTodayAmount ? 0 : (s.suggestedAmount ?? 0),
    }));
  const filled = lines.filter((l) => l.amount > 0);
  const locked = !!draft && draft.state !== "editing";
  const valid =
    !Object.keys(invalid).length &&
    filled.every((l) => students.some((s) => s.accountId === l.accountId)) &&
    depositFormSchema.safeParse({ classGroupId: group, lines: filled }).success;

  function keep(next: Draft | null) {
    setReason("");
    const saved = saveDraft(scope, next);
    setFailed(!saved);
    setDraft(next);
    return saved;
  }

  async function send(current: Draft) {
    if (sending.current || !isDraftCurrent(current)) return;
    if (!navigator.onLine) {
      keep(current);
      return;
    }
    sending.current = true;
    const sent = { ...current, state: "sent" as const };
    if (!keep(sent)) {
      sending.current = false;
      return;
    }
    try {
      const result = await mutateAsync({
        unit,
        key: sent.key,
        form: { classGroupId: group, lines: sent.lines },
      });
      if (readDraft(scope)?.key !== sent.key) return;
      keep(null);
      setReceipt(result);
    } catch (error) {
      if (
        isKnownRefusal(error, { firstAttempt: current.state === "queued" }) &&
        readDraft(scope)?.key === sent.key
      ) {
        keep(
          newDraft(
            students.map(({ accountId }) => ({
              accountId,
              amount: sent.lines.find((l) => l.accountId === accountId)?.amount ?? 0,
            })),
          ),
        );
        setReason(errorMessage(error));
      }
    } finally {
      sending.current = false;
    }
  }

  useRecovery(scope, draft, send, () => {
    setDraft(null);
    setReview(false);
    setInvalid({});
  });
  function submit() {
    if (locked) {
      void send(draft);
      return;
    }
    if (!valid) return;
    if (!review) {
      if (!draft) keep(newDraft(lines));
      setReview(true);
      return;
    }
    setReview(false);
    void send({ ...(draft ?? newDraft(filled)), state: "queued", lines: filled });
  }
  return {
    receipt,
    setReceipt,
    setCleared,
    lines,
    students,
    invalid,
    setInvalid,
    review,
    setReview,
    reason,
    failed,
    draft,
    keep,
    filled,
    isPending,
    valid,
    submit,
    locked,
  };
}

export function RosterForm(props: RosterProps) {
  const { className, accounts, roster } = props;
  const {
    receipt,
    setReceipt,
    setCleared,
    lines,
    students,
    invalid,
    setInvalid,
    review,
    setReview,
    reason,
    failed,
    draft,
    keep,
    filled,
    isPending,
    valid,
    submit,
    locked,
  } = useRosterDraft(props);
  if (receipt)
    return (
      <DepositReceipt
        deposit={receipt}
        identity={captureIdentity(
          className,
          accounts,
          receipt.lines?.map((l) => l.accountId) ?? [],
        )}
        onDismiss={() => {
          setReceipt(null);
          setCleared(true);
        }}
      />
    );
  if (!lines.length) return <output>{m.deposit_empty()}</output>;
  return (
    <form
      className="flex flex-col gap-4"
      onKeyDownCapture={ignoreHeldEnter}
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
    >
      <p>
        {className} · {formatDate(new Date(roster.postedOn + "T05:00:00Z"))}
      </p>
      {lines.map(({ accountId, amount }, index) => {
        const student = students.find((s) => s.accountId === accountId);
        const id = "deposit-" + accountId;
        return (
          <Field
            key={id}
            htmlFor={id}
            label={m.deposit_row({
              field: student?.studentName ?? m.deposit_receipt_student_unknown(),
              row: index + 1,
            })}
            error={invalid[accountId] ? amountError() : null}
          >
            <Input
              id={id}
              inputMode="numeric"
              readOnly={locked || review}
              value={invalid[accountId] ?? (amount || "")}
              onChange={(e) => {
                const raw = e.target.value;
                const value = parseAmount(raw);
                const errors = { ...invalid };
                if (raw && !value) errors[accountId] = raw;
                else delete errors[accountId];
                setInvalid(errors);
                const updated = lines.map((l) =>
                  l.accountId === accountId ? { accountId, amount: value } : l,
                );
                keep({ ...(draft ?? newDraft(updated)), lines: updated });
              }}
            />
            {amount > 0 && student?.suggestedAmount === amount && (
              <span className="text-sm">{m.deposit_suggestion()}</span>
            )}
          </Field>
        );
      })}
      <output aria-live="polite">
        {m.cs_savers({ count: filled.length })} · {m.deposit_receipt_total()}{" "}
        {formatRupiah(sumRupiah(filled.map((l) => l.amount)))}
      </output>
      {reason && <p role="alert">{reason}</p>}
      {failed ? <p role="alert">{m.deposit_storage()}</p> : draft && <p>{m.deposit_expiry()}</p>}
      {locked && !isPending && (
        <output>{draft?.state === "queued" ? m.deposit_offline() : m.deposit_unknown()}</output>
      )}
      {review && (
        <Button variant="secondary" type="button" onClick={() => setReview(false)}>
          {m.deposit_edit()}
        </Button>
      )}
      <Button type="submit" disabled={isPending || (!locked && !valid)}>
        {submitLabel(locked, review)}
      </Button>
    </form>
  );
}

function useRecovery(
  scope: string,
  draft: Draft | null,
  send: (current: Draft) => Promise<void>,
  onExpire: () => void,
) {
  const retry = useEffectEvent(send);
  useEffect(() => {
    function resume() {
      const current = readDraft(scope);
      if (current && current.state !== "editing" && navigator.onLine) void retry(current);
    }
    resume();
    window.addEventListener("online", resume);
    return () => window.removeEventListener("online", resume);
  }, [scope]);

  const reset = useEffectEvent(onExpire);
  useEffect(() => {
    if (!draft) return undefined;
    const timer = setTimeout(
      () => {
        if (readDraft(scope)?.key === draft.key) saveDraft(scope, null);
        reset();
      },
      Math.max(0, draft.expires - Date.now()),
    );
    const warn = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => {
      window.removeEventListener("beforeunload", warn);
      clearTimeout(timer);
    };
  }, [scope, draft]);
}

function submitLabel(locked: boolean, review: boolean) {
  return locked ? m.deposit_resend() : review ? m.deposit_confirm() : m.deposit_review();
}
