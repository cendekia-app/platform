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
import { ArrowLeftIcon, CheckIcon, PlusIcon } from "@phosphor-icons/react";
import { useMemo, useRef, useState } from "react";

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
  /** Undefined when the policy could not be read; null when confirmed unlimited. */
  maxPerTransaction: number | null | undefined;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onOpenRequest: (request: WithdrawalRequest) => void;
};

/** Record a withdrawal: find the student, see balance, limit and what remains, then save. */
export function WithdrawalFormSheet(props: Props) {
  // A new form each time it opens, so nothing carries over to the next student.
  return props.open ? <Form {...props} /> : null;
}

type Problem = { field: "student" | "amount" | "source"; message: string };

function useWithdrawalForm({ unit, maxPerTransaction, onOpenChange }: Props) {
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
  // cashSources keeps only accounts the caller may pay from (safe for a treasurer, own drawer for a teller).
  const usual =
    sources.data?.find((item) => item.kind === "safe") ??
    (sources.data?.length === 1 ? sources.data[0] : undefined);
  const chosenSource = sourceId || (usual?.id ?? "");
  const amountError = student ? amountMessage(amount, student, maxPerTransaction) : undefined;
  const dirty = !saved && (!!accountId || amount > 0 || !!note);

  const close = () => onOpenChange(false);
  const request = (next: boolean) => {
    // An unresolved save keeps its key and body here; closing would drop both and a second save could post twice.
    if (next || write.busy) return;
    if (dirty) setDiscarding(true);
    else close();
  };

  const firstProblem = (): Problem | null => {
    if (!student) return { field: "student", message: m.withdrawal_need_student() };
    if (amount <= 0) return { field: "amount", message: m.withdrawal_need_amount() };
    if (amountError) return { field: "amount", message: amountError };
    return chosenSource ? null : { field: "source", message: m.withdrawal_need_source() };
  };
  const focus = (field: Problem["field"]) => {
    if (field === "student") studentRef.current?.focus();
    else
      (field === "amount" ? amountRef : sourceRef).current
        ?.querySelector<HTMLElement>("input,button")
        ?.focus();
  };
  const submit = () => {
    const found = firstProblem();
    setProblem(found);
    if (found) return focus(found.field);
    setOffline(!navigator.onLine);
    if (!navigator.onLine) return;
    const input = {
      accountId,
      amount,
      paidFromAccountId: chosenSource,
      ...(note.trim() && { note: note.trim() }),
    };
    write.send((headers) => withdrawals.create(input, headers));
  };
  const again = () => {
    setSaved(null);
    setAccountId("");
    setSearch("");
    setAmount(0);
    setNote("");
  };
  const pickStudent = (id: string) => {
    setAccountId(id);
    setSearch("");
    setProblem(null);
  };

  return {
    students,
    sources,
    search,
    setSearch,
    amount,
    setAmount,
    note,
    setNote,
    problem,
    setProblem,
    offline,
    discarding,
    setDiscarding,
    saved,
    studentRef,
    amountRef,
    sourceRef,
    write,
    student,
    chosenSource,
    setSourceId,
    amountError,
    close,
    request,
    submit,
    again,
    pickStudent,
  };
}

type FormState = ReturnType<typeof useWithdrawalForm>;

function Form(props: Props) {
  const form = useWithdrawalForm(props);
  const { saved, write } = form;
  return (
    <Sheet open={props.open} onOpenChange={form.request}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{saved ? m.withdrawal_done_recorded() : m.withdrawal_record()}</SheetTitle>
          {!saved && <SheetDescription>{m.withdrawal_record_hint()}</SheetDescription>}
        </SheetHeader>
        <SheetBody>
          {saved ? (
            <Recorded
              saved={saved}
              onOpen={() => {
                form.close();
                props.onOpenRequest(saved);
              }}
            />
          ) : (
            <Fields form={form} maxPerTransaction={props.maxPerTransaction} />
          )}
          {form.offline && (
            <p role="alert" className="mt-3 text-sm text-destructive-ink">
              {m.withdrawal_offline()}
            </p>
          )}
          <CashWriteState write={write} />
        </SheetBody>
        <Footer form={form} />
      </SheetContent>
      <Discard open={form.discarding} onOpenChange={form.setDiscarding} onDiscard={form.close} />
    </Sheet>
  );
}

function Recorded({ saved, onOpen }: { saved: WithdrawalRequest; onOpen: () => void }) {
  const action = useMemo(
    () => <Button onClick={onOpen}>{m.withdrawal_open_request()}</Button>,
    [onOpen],
  );
  return (
    <FlowTrail
      done={m.withdrawal_recorded_summary({
        student: saved.student,
        amount: formatRupiah(saved.amount),
      })}
      next={saved.requestedByViewer ? m.withdrawal_next_desk() : m.withdrawal_next_desk_you()}
      action={action}
    />
  );
}

function Fields({
  form,
  maxPerTransaction,
}: {
  form: FormState;
  maxPerTransaction: number | null | undefined;
}) {
  const { students, sources, student, problem, amountError } = form;
  if (students.isPending || sources.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-10" />
        <Skeleton className="h-24" />
        <Skeleton className="h-10" />
      </SkeletonGroup>
    );
  }
  if (students.isError || sources.isError) {
    return (
      <ErrorState
        onRetry={() => {
          void students.refetch();
          void sources.refetch();
        }}
      />
    );
  }
  return (
    <fieldset disabled={form.write.busy} className="flex min-w-0 flex-col gap-4">
      {student ? (
        <StudentCard
          student={student}
          maxPerTransaction={maxPerTransaction}
          amount={amountError ? 0 : form.amount}
          onChange={() => form.pickStudent("")}
        />
      ) : (
        <StudentSearch
          ref={form.studentRef}
          students={students.data}
          search={form.search}
          onSearch={form.setSearch}
          onPick={form.pickStudent}
          error={problem?.field === "student" ? problem.message : undefined}
        />
      )}
      <div ref={form.amountRef}>
        <Field
          label={m.withdrawal_form_amount()}
          error={amountError ?? (problem?.field === "amount" ? problem.message : undefined)}
        >
          <RupiahInput
            value={form.amount}
            onValueChange={(value) => {
              form.setAmount(value);
              form.setProblem(null);
            }}
          />
        </Field>
      </div>
      <div ref={form.sourceRef}>
        <Source form={form} />
      </div>
      <Field label={m.withdrawal_note()}>
        <Input value={form.note} maxLength={200} onChange={(e) => form.setNote(e.target.value)} />
      </Field>
    </fieldset>
  );
}

function Source({ form }: { form: FormState }) {
  const items = form.sources.data ?? [];
  if (items.length === 0) {
    return (
      <p role="alert" className="text-sm text-destructive-ink">
        {m.withdrawal_source_none()}
      </p>
    );
  }
  return (
    <Field
      label={m.withdrawal_source_label()}
      error={form.problem?.field === "source" ? form.problem.message : undefined}
    >
      <Select
        value={form.chosenSource || undefined}
        onValueChange={(id) => {
          form.setSourceId(id);
          form.setProblem(null);
        }}
        options={items.map((item) => ({ value: item.id, label: item.label }))}
      />
    </Field>
  );
}

function Footer({ form }: { form: FormState }) {
  if (form.saved) {
    return (
      <SheetFooter>
        <Button variant="ghost" onClick={form.close}>
          {m.withdrawal_done_close()}
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={form.again}>
          <PlusIcon aria-hidden />
          {m.withdrawal_new()}
        </Button>
      </SheetFooter>
    );
  }
  return (
    <SheetFooter>
      <Button variant="ghost" disabled={form.write.busy} onClick={() => form.request(false)}>
        {m.withdrawal_form_cancel()}
      </Button>
      <Button
        variant="primary"
        className="sm:ml-auto"
        loading={form.write.busy && !form.write.retry}
        onClick={form.submit}
      >
        <CheckIcon aria-hidden />
        {m.withdrawal_form_submit()}
      </Button>
    </SheetFooter>
  );
}

function Discard({
  open,
  onOpenChange,
  onDiscard,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDiscard: () => void;
}) {
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.withdrawal_discard_title()}</AlertDialogTitle>
          <AlertDialogDescription>{m.withdrawal_discard_body()}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="primary">
              <ArrowLeftIcon aria-hidden />
              {m.withdrawal_keep_editing()}
            </Button>
          </AlertDialogCancel>
          <AlertDialogAction asChild>
            <Button variant="danger" onClick={onDiscard}>
              {m.withdrawal_discard_confirm()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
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
  maxPerTransaction: number | null | undefined;
  amount: number;
  onChange: () => void;
}) {
  const limitText =
    maxPerTransaction === undefined
      ? m.withdrawal_limit_unknown()
      : maxPerTransaction === null
        ? m.withdrawal_limit_none()
        : formatRupiah(maxPerTransaction);
  const facts = [
    [m.withdrawal_balance(), formatRupiah(student.balance)],
    [m.withdrawal_limit(), limitText],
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
          <div key={label} className="flex flex-col justify-between gap-0.5">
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
  maxPerTransaction: number | null | undefined,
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
