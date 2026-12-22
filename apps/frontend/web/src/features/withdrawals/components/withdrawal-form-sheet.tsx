import { formatRupiah } from "@cendekia/i18n";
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
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useRef, useState } from "react";

import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import { useCashSources, useStudentAccounts } from "../hooks/use-withdrawals";
import {
  validateWithdrawalAmount,
  type StudentAccount,
  type WithdrawalRequest,
} from "../model/withdrawal-repository";

type Props = {
  unit: string;
  maxPerTransaction: number | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onOpenRequest: (id: string) => void;
};

/** Record a withdrawal: find the student, see balance, limit and what remains, then save. */
export function WithdrawalFormSheet(props: Props) {
  // A new form each time it opens, so nothing carries over to the next student.
  return props.open ? <Form {...props} /> : null;
}

type Problem = { field: "student" | "amount" | "source"; message: string };

function Form({ unit, maxPerTransaction, open, onOpenChange, onOpenRequest }: Props) {
  const { withdrawals } = useRepositories();
  const students = useStudentAccounts(unit);
  const sources = useCashSources(unit);
  const [search, setSearch] = useState("");
  const [accountId, setAccountId] = useState("");
  const [amount, setAmount] = useState(0);
  const [sourceId, setSourceId] = useState("");
  const [note, setNote] = useState("");
  const [problem, setProblem] = useState<Problem | null>(null);
  const [offline, setOffline] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const [saved, setSaved] = useState<WithdrawalRequest | null>(null);
  const studentRef = useRef<HTMLInputElement>(null);
  const amountRef = useRef<HTMLDivElement>(null);
  const sourceRef = useRef<HTMLDivElement>(null);
  const write = useCashWrite<WithdrawalRequest>(unit, setSaved);

  const student = students.data?.find((item) => item.accountId === accountId);
  // The server lets a treasurer pay only from the safe and a teller only from their own drawer, which is all they see.
  const usual =
    sources.data?.find((item) => item.kind === "safe") ??
    (sources.data?.length === 1 ? sources.data[0] : undefined);
  const chosenSource = sourceId || (usual?.id ?? "");
  const amountError = student ? amountMessage(amount, student, maxPerTransaction) : undefined;
  const dirty = !saved && (!!accountId || amount > 0 || !!note);

  const close = () => onOpenChange(false);
  const request = (next: boolean) => {
    if (next) return;
    if (dirty && !write.busy) setDiscarding(true);
    else close();
  };

  const submit = () => {
    const found: Problem | null = !student
      ? { field: "student", message: m.withdrawal_need_student() }
      : amount <= 0
        ? { field: "amount", message: m.withdrawal_need_amount() }
        : amountError
          ? { field: "amount", message: amountError }
          : !chosenSource
            ? { field: "source", message: m.withdrawal_need_source() }
            : null;
    setProblem(found);
    if (found) {
      const target =
        found.field === "student"
          ? studentRef.current
          : (found.field === "amount" ? amountRef : sourceRef).current?.querySelector<HTMLElement>(
              "input,button",
            );
      target?.focus();
      return;
    }
    setOffline(!navigator.onLine);
    if (!navigator.onLine) return;
    write.send((headers) =>
      withdrawals.create(
        {
          accountId,
          amount,
          paidFromAccountId: chosenSource,
          ...(note.trim() && { note: note.trim() }),
        },
        headers,
      ),
    );
  };

  return (
    <Sheet open={open} onOpenChange={request}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{saved ? m.withdrawal_done_recorded() : m.withdrawal_record()}</SheetTitle>
          {!saved && <SheetDescription>{m.withdrawal_pin_review_desc()}</SheetDescription>}
        </SheetHeader>
        <SheetBody>
          {saved ? (
            <FlowTrail
              done={`${saved.student} · ${formatRupiah(saved.amount)}`}
              next={
                saved.requestedByViewer ? m.withdrawal_next_desk() : m.withdrawal_next_desk_you()
              }
              action={
                <Button
                  onClick={() => {
                    close();
                    onOpenRequest(saved.id);
                  }}
                >
                  {m.withdrawal_open_request()}
                </Button>
              }
            />
          ) : students.isPending || sources.isPending ? (
            <SkeletonGroup>
              <Skeleton className="h-10" />
              <Skeleton className="h-24" />
              <Skeleton className="h-10" />
            </SkeletonGroup>
          ) : students.isError || sources.isError ? (
            <ErrorState
              onRetry={() => {
                void students.refetch();
                void sources.refetch();
              }}
            />
          ) : (
            <fieldset disabled={write.busy} className="flex min-w-0 flex-col gap-4">
              {student ? (
                <StudentCard
                  student={student}
                  maxPerTransaction={maxPerTransaction}
                  amount={amountError ? 0 : amount}
                  onChange={() => {
                    setAccountId("");
                    setSearch("");
                  }}
                />
              ) : (
                <StudentSearch
                  ref={studentRef}
                  students={students.data}
                  search={search}
                  onSearch={setSearch}
                  onPick={(id) => {
                    setAccountId(id);
                    setProblem(null);
                  }}
                  error={problem?.field === "student" ? problem.message : undefined}
                />
              )}
              <div ref={amountRef}>
                <Field
                  label={m.withdrawal_form_amount()}
                  error={amountError ?? (problem?.field === "amount" ? problem.message : undefined)}
                >
                  <RupiahInput
                    value={amount}
                    onValueChange={(value) => {
                      setAmount(value);
                      setProblem(null);
                    }}
                  />
                </Field>
              </div>
              <div ref={sourceRef}>
                {sources.data.length === 0 ? (
                  <p role="alert" className="text-sm text-destructive-ink">
                    {m.withdrawal_source_none()}
                  </p>
                ) : (
                  <Field
                    label={m.withdrawal_source_label()}
                    error={problem?.field === "source" ? problem.message : undefined}
                  >
                    <Select
                      value={chosenSource || undefined}
                      onValueChange={(id) => {
                        setSourceId(id);
                        setProblem(null);
                      }}
                      options={sources.data.map((item) => ({ value: item.id, label: item.label }))}
                    />
                  </Field>
                )}
              </div>
              <Field label={m.withdrawal_note()}>
                <Input value={note} maxLength={200} onChange={(e) => setNote(e.target.value)} />
              </Field>
            </fieldset>
          )}
          {offline && (
            <p role="alert" className="mt-3 text-sm text-destructive-ink">
              {m.withdrawal_offline()}
            </p>
          )}
          <CashWriteState write={write} />
        </SheetBody>
        <SheetFooter>
          {saved ? (
            <>
              <Button variant="ghost" onClick={close}>
                {m.withdrawal_done_close()}
              </Button>
              <Button
                variant="primary"
                className="sm:ml-auto"
                onClick={() => {
                  setSaved(null);
                  setAccountId("");
                  setSearch("");
                  setAmount(0);
                  setNote("");
                }}
              >
                {m.withdrawal_new()}
              </Button>
            </>
          ) : (
            <>
              <Button variant="ghost" onClick={() => request(false)}>
                {m.withdrawal_form_cancel()}
              </Button>
              <Button
                variant="primary"
                className="sm:ml-auto"
                loading={write.busy && !write.retry}
                onClick={submit}
              >
                {m.withdrawal_form_submit()}
              </Button>
            </>
          )}
        </SheetFooter>
      </SheetContent>
      <AlertDialog open={discarding} onOpenChange={setDiscarding}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{m.withdrawal_discard_title()}</AlertDialogTitle>
            <AlertDialogDescription>{m.withdrawal_discard_body()}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel asChild>
              <Button variant="primary">{m.withdrawal_keep_editing()}</Button>
            </AlertDialogCancel>
            <AlertDialogAction asChild>
              <Button variant="danger" onClick={close}>
                {m.withdrawal_discard_confirm()}
              </Button>
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Sheet>
  );
}

const shown = 8;

function StudentSearch({
  ref,
  students,
  search,
  onSearch,
  onPick,
  error,
}: {
  ref: React.Ref<HTMLInputElement>;
  students: StudentAccount[];
  search: string;
  onSearch: (value: string) => void;
  onPick: (accountId: string) => void;
  error: string | undefined;
}) {
  const query = search.trim().toLowerCase();
  const matches = students.filter((item) =>
    `${item.name} ${item.className ?? ""}`.toLowerCase().includes(query),
  );
  return (
    <div className="flex flex-col gap-2">
      <Field label={m.withdrawal_search_student()} error={error}>
        <Input
          ref={ref}
          type="search"
          autoComplete="off"
          value={search}
          onChange={(event) => onSearch(event.target.value)}
        />
      </Field>
      {query &&
        (matches.length ? (
          <ul className="divide-y rounded-lg border">
            {matches.slice(0, shown).map((item) => (
              <li key={item.accountId}>
                <button
                  type="button"
                  className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left outline-none hover:bg-subtle focus-visible:shadow-focus"
                  onClick={() => onPick(item.accountId)}
                >
                  <span className="min-w-0">
                    <span className="block font-medium">{item.name}</span>
                    <span className="block text-xs text-muted-foreground">{item.className}</span>
                  </span>
                  <span className="text-sm tabular">{formatRupiah(item.balance)}</span>
                </button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">{m.withdrawal_search_none()}</p>
        ))}
      {query && matches.length > shown && (
        <p className="text-xs text-muted-foreground">
          {m.withdrawal_search_more({ count: matches.length })}
        </p>
      )}
    </div>
  );
}

function StudentCard({
  student,
  maxPerTransaction,
  amount,
  onChange,
}: {
  student: StudentAccount;
  maxPerTransaction: number | null;
  amount: number;
  onChange: () => void;
}) {
  const facts = [
    [m.withdrawal_balance(), formatRupiah(student.balance)],
    [
      m.withdrawal_limit(),
      maxPerTransaction === null ? m.withdrawal_limit_none() : formatRupiah(maxPerTransaction),
    ],
    [m.withdrawal_remaining(), formatRupiah(Math.max(0, student.balance - amount))],
  ] as const;
  return (
    <section className="rounded-lg bg-subtle p-4">
      <div className="flex items-center justify-between gap-3">
        <p className="min-w-0 font-semibold">
          {student.name}
          {student.className && (
            <span className="ml-2 text-sm font-normal text-muted-foreground">
              {student.className}
            </span>
          )}
        </p>
        <Button size="sm" onClick={onChange}>
          {m.withdrawal_change_student()}
        </Button>
      </div>
      <dl className="mt-3 grid grid-cols-3 gap-2 text-sm">
        {facts.map(([label, value]) => (
          <div key={label}>
            <dt className="text-xs text-muted-foreground">{label}</dt>
            <dd className="font-semibold tabular">{value}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

function amountMessage(
  amount: number,
  student: StudentAccount,
  maxPerTransaction: number | null,
): string | undefined {
  const code = validateWithdrawalAmount(amount, student.balance, maxPerTransaction);
  if (!code || code === "empty") return undefined;
  if (code === "non_integer") return m.withdrawal_err_non_integer();
  if (code === "exceeds_max")
    return m.withdrawal_err_exceeds_max({ max: formatRupiah(maxPerTransaction ?? 0) });
  return m.withdrawal_err_exceeds_balance({
    student: student.name,
    balance: formatRupiah(student.balance),
  });
}
