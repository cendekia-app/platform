import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { isRupiah } from "@cendekia/core/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { ArrowsClockwiseIcon, CheckIcon, ClockIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";

import { errorMessage } from "~/api/errors";

import { useTellerDeposit, useUsualDeposit } from "../hooks/use-live-desk";
import { keyFor, type HeldKey } from "../model/submission-key";
import { tellerProblemOf } from "../model/teller-problem";
import { DepositStudent, type DeskPick } from "./student-finder";

function focusOnMount(node: HTMLElement | null) {
  node?.focus();
}

const COMMON = [10_000, 20_000, 50_000, 100_000];

/** Takes the amount for one student and records it. */
export function DepositForm({
  student,
  keys,
  onChange,
  onRecorded,
}: {
  student: DeskPick;
  /** The unresolved submissions by their body, kept above this form so they survive "Ganti murid". */
  keys: Map<string, HeldKey>;
  onChange: () => void;
  onRecorded: (deposit: CollectiveDeposit) => void;
}) {
  const deposit = useTellerDeposit();
  const usual = useUsualDeposit(student.accountId).data;
  const [typed, setTyped] = useState<number>();
  const [problem, setProblem] = useState<string>();
  // The usual amount fills an untouched field only: it never replaces what the teller typed.
  const amount = typed ?? usual?.suggestedAmount ?? 0;
  const valid = amount > 0 && isRupiah(amount);
  // Two submissions can arrive before the mutation's pending state reaches the form.
  const sending = useRef(false);

  function record() {
    if (!valid || sending.current) return;
    setProblem(undefined);
    const input = {
      accountId: student.accountId,
      amount,
      ...(student.cardId && { cardId: student.cardId }),
    };
    // One key per submission: a retry of the same deposit reuses it, a changed amount gets a new one.
    const body = JSON.stringify(input);
    const held = keyFor(keys.get(body), body, () => crypto.randomUUID());
    keys.set(body, held);
    sending.current = true;
    deposit.mutate(
      { input, key: held.key },
      {
        onSuccess: (recorded) => {
          // Acknowledged: the key is spent. Anything else leaves it for the retry.
          keys.delete(body);
          onRecorded(recorded);
        },
        onError: (error) => {
          sending.current = false;
          setProblem(tellerProblemOf(error) ?? errorMessage(error));
        },
      },
    );
  }

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        record();
      }}
    >
      <Card>
        <CardBody className="gap-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <DepositStudent student={student} />
            <Button disabled={deposit.isPending} onClick={onChange}>
              <ArrowsClockwiseIcon aria-hidden /> {m.teller_change()}
            </Button>
          </div>
          <StudentFacts student={student} today={usual?.depositedTodayAmount ?? 0} />
          <Amount
            amount={amount}
            pending={deposit.isPending}
            error={problem ?? (typed === 0 ? m.cash_need_amount() : undefined)}
            onAmount={(value) => {
              setProblem(undefined);
              setTyped(value);
            }}
          />
        </CardBody>
        <CardFooter actions>
          <Button
            type="submit"
            variant="primary"
            className="w-full"
            loading={deposit.isPending}
            disabled={!valid}
            onKeyDown={(event) => {
              if (event.key === "Enter" && event.repeat) event.preventDefault();
            }}
          >
            <CheckIcon aria-hidden />
            {m.teller_record()}
          </Button>
        </CardFooter>
      </Card>
    </form>
  );
}

function StudentFacts({ student, today }: { student: DeskPick; today: number }) {
  const pending = student.pendingAmount;
  return (
    <div className="grid gap-2 text-sm">
      <dl className="grid gap-2">
        <CashLine label={m.teller_balance()} value={student.balance} />
        {pending !== undefined && pending > 0 && (
          <CashLine label={m.teller_waiting()} value={pending} />
        )}
        {today > 0 && <CashLine label={m.teller_deposited_today_label()} value={today} />}
      </dl>
      {pending === undefined && (
        <p className="flex items-center gap-1.5 text-muted-foreground">
          <ClockIcon aria-hidden />
          {m.teller_waiting_withheld()}
        </p>
      )}
    </div>
  );
}

function CashLine({ label, value }: { label: string; value: number }) {
  return (
    <div className="flex flex-wrap items-baseline justify-between gap-x-2">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-semibold whitespace-nowrap tabular">{formatRupiah(value)}</dd>
    </div>
  );
}

function Amount({
  amount,
  pending,
  error,
  onAmount,
}: {
  amount: number;
  pending: boolean;
  error: string | undefined;
  onAmount: (value: number) => void;
}) {
  return (
    <>
      <Field label={m.teller_amount()} error={error}>
        <RupiahInput
          ref={focusOnMount}
          value={amount}
          disabled={pending}
          onKeyDown={(event) => {
            if (event.key === "Enter" && (event.repeat || event.nativeEvent.isComposing))
              event.preventDefault();
          }}
          onValueChange={onAmount}
        />
      </Field>
      <div className="grid grid-cols-2 gap-2 @lg:grid-cols-4">
        {COMMON.map((value) => (
          <Button
            key={value}
            disabled={pending}
            aria-pressed={amount === value}
            onClick={() => onAmount(value)}
            className="tabular"
          >
            {formatRupiah(value)}
          </Button>
        ))}
      </div>
    </>
  );
}
