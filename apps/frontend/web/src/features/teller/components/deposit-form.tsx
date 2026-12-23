import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Tags } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { ArrowsClockwiseIcon, CheckIcon, UserIcon } from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import { errorMessage } from "~/api/errors";

import { useTellerDeposit, useUsualDeposit } from "../hooks/use-live-desk";
import { keyFor, type HeldKey } from "../model/submission-key";
import { tellerProblemOf } from "../model/teller-problem";
import type { DeskPick } from "./student-finder";

const userIcon = <UserIcon />;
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
  const valid = amount > 0 && Number.isSafeInteger(amount);
  const formId = "teller-live-form";
  const changeAction = useMemo(
    () => (
      // A deposit in flight must finish here: its receipt is shown by the form that sent it.
      <Button size="xs" variant="ghost" disabled={deposit.isPending} onClick={onChange}>
        <ArrowsClockwiseIcon />
        {m.teller_change()}
      </Button>
    ),
    [onChange, deposit.isPending],
  );

  function record() {
    if (!valid || deposit.isPending) return;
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
    deposit.mutate(
      { input, key: held.key },
      {
        onSuccess: (recorded) => {
          // Acknowledged: the key is spent. Anything else leaves it for the retry.
          keys.delete(body);
          onRecorded(recorded);
        },
        onError: (error) => setProblem(tellerProblemOf(error) ?? errorMessage(error)),
      },
    );
  }

  return (
    <Card>
      <CardHeader icon={userIcon} title={m.teller_student()} actions={changeAction} />
      <form
        id={formId}
        className="flex flex-col gap-5 p-5"
        onSubmit={(event) => {
          event.preventDefault();
          record();
        }}
      >
        <div className="flex items-center gap-3">
          <Avatar aria-hidden="true" name={student.studentName} size="lg" />
          <div className="min-w-0 flex-1">
            <strong className="block text-lg font-semibold wrap-anywhere">
              {student.studentName}
            </strong>
            <Tags items={[student.className]} />
          </div>
        </div>
        <StudentFacts student={student} today={usual?.depositedTodayAmount ?? 0} />
        <Field label={m.teller_amount()} error={problem}>
          <RupiahInput ref={focusOnMount} value={amount} onValueChange={setTyped} />
        </Field>
        <div className="grid grid-cols-2 gap-2 @md:grid-cols-4">
          {COMMON.map((value) => (
            <button
              key={value}
              type="button"
              aria-pressed={amount === value}
              onClick={() => setTyped(value)}
              className={cn(
                "min-h-11 rounded-lg text-sm font-medium tabular outline-none focus-visible:shadow-focus",
                amount === value
                  ? "bg-primary-soft text-primary-ink ring-1 ring-primary"
                  : "bg-subtle text-foreground ring-hairline hover:bg-muted",
              )}
            >
              {formatRupiah(value)}
            </button>
          ))}
        </div>
      </form>
      <CardFooter actions>
        <Button
          type="submit"
          form={formId}
          variant="primary"
          className="w-full sm:ml-auto sm:w-auto"
          loading={deposit.isPending}
          disabled={!valid}
        >
          <CheckIcon />
          {m.teller_record()}
        </Button>
      </CardFooter>
    </Card>
  );
}

function StudentFacts({ student, today }: { student: DeskPick; today: number }) {
  const facts = [
    [m.teller_balance(), formatRupiah(student.balance)],
    // Cash the server withholds during a blind count says so instead of reading as zero.
    [
      m.teller_waiting(),
      student.pendingAmount === undefined
        ? m.teller_waiting_withheld()
        : formatRupiah(student.pendingAmount),
    ],
    ...(today > 0 ? [[m.teller_deposited_today_label(), formatRupiah(today)] as const] : []),
  ] as const;
  return (
    <dl className="grid grid-cols-2 gap-3 rounded-lg bg-subtle p-4 text-sm @md:grid-cols-3">
      {facts.map(([label, value]) => (
        <div key={label} className="flex flex-col justify-between gap-0.5">
          <dt className="text-xs text-muted-foreground">{label}</dt>
          <dd className="font-semibold tabular">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
