import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Progress } from "@cendekia/ui/components/progress";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Tag, Tags } from "@cendekia/ui/components/tag";
import {
  UserIcon,
  ArrowDownLeftIcon,
  ShoppingBagIcon,
  ClockIcon,
  QrCodeIcon,
  PrinterIcon,
} from "@heroicons/react/24/outline";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { Money } from "~/components/dashboard/money";
import { RouteLink } from "~/components/dashboard/route-link";
import { Block } from "~/components/page/page";

import { useDesk, type Session } from "../hooks/use-desk";
import { totals, validAmount, type Student, type Transaction } from "../model/teller-repository";
import { DeskCard, CardFooter } from "./desk-card";
import { CashLink, day, DeskLayout, Transactions } from "./desk-layout";
import { Avatar } from "./student-avatar";

function printReceipt(row: Transaction) {
  const slip = window.open("", "_blank");
  if (!slip) return;
  slip.document.title = m.teller_receipt();
  const text = slip.document.createElement("p");
  text.innerText = [
    m.teller_receipt(),
    day + " · " + row.at,
    row.id,
    row.name + " · " + row.group,
    formatRupiah(row.amount),
    m.teller_demo(),
  ].join("\n");
  slip.document.body.append(text);
  slip.print();
  slip.close();
}
function DepositForm({ session }: { session: Session }) {
  const { desk } = session;

  const [returnToScan, setReturnToScan] = useState(false);
  const [pick, setPick] = useState<{ student: Student; qr: boolean }>();
  const [amount, setAmount] = useState(0);
  const [receipt, setReceipt] = useState<Transaction>();
  function reset() {
    setReturnToScan(true);
    setPick(undefined);
    setAmount(0);
    setReceipt(undefined);
  }
  if (receipt)
    return (
      <div className="grid gap-4">
        <div aria-live="polite">
          <h2 className="text-lg font-semibold">{m.teller_receipt()}</h2>
          <Tags items={[receipt.id, receipt.at]} />
          <p>
            {receipt.name} <Tag>{receipt.group}</Tag>
          </p>
          <strong className="text-xl tabular">
            <Money value={receipt.amount} size="lg" />
          </strong>
        </div>
        <Button
          ref={(node) => {
            node?.focus();
          }}
          onClick={() => printReceipt(receipt)}
        >
          <PrinterIcon />
          {m.teller_print()}
        </Button>
        <Button
          variant="primary"
          className="h-auto max-w-full py-2 whitespace-normal"
          onClick={reset}
        >
          {m.teller_next()}
        </Button>
      </div>
    );
  if (!pick)
    return <StudentPicker returnToScan={returnToScan} students={desk.students} setPick={setPick} />;
  const { student, qr } = pick;
  const valid = validAmount(desk, student, amount);
  return (
    <form
      className="flex flex-1 flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        if (!valid) return;
        const updated = session.deposit({ nis: student.nis, qr, amount });
        if (updated !== desk) setReceipt(updated.rows[0]);
      }}
    >
      <div className="flex flex-wrap items-center justify-end gap-2">
        <Button variant="ghost" onClick={reset}>
          {m.teller_change()}
        </Button>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <Avatar aria-hidden="true" index={student.portrait} size="lg" />
        <div>
          <strong>{student.name}</strong>
          <p>
            <Tags items={[student.group, "NIS " + student.nis]} />
          </p>
        </div>
        <div className="ms-auto text-end">
          {m.teller_balance()}
          <p className="font-semibold tabular">
            <Money value={student.balance} />
          </p>
        </div>
      </div>
      <div className="grid gap-2 rounded-md bg-subtle p-3">
        {m.teller_canteen()} · {formatRupiah(student.canteen)} / {formatRupiah(student.limit)}
        <Progress
          size="sm"
          aria-label={m.teller_canteen()}
          value={student.canteen}
          max={student.limit}
        />
      </div>
      <Field label={m.teller_amount()}>
        <RupiahInput ref={focusAmount} value={amount} onValueChange={setAmount} />
      </Field>
      <div className="grid grid-cols-2 gap-2 @3xl:grid-cols-4">
        {[10000, 20000, 50000, 100000].map((n) => (
          <Button
            key={n}
            aria-pressed={amount === n}
            className="h-auto px-1 py-2 whitespace-normal"
            onClick={() => setAmount(n)}
          >
            {formatRupiah(n)}
          </Button>
        ))}
      </div>
      <CardFooter>
        <p aria-live="polite">
          {amount && !valid
            ? m.teller_limit()
            : m.teller_after() + " · " + formatRupiah(student.balance + amount)}
        </p>
        <Button type="submit" variant="primary" disabled={!valid}>
          {m.teller_record()}
        </Button>
      </CardFooter>
    </form>
  );
}
function focusAmount(node: HTMLInputElement | null) {
  node?.focus();
}
const actions = (
  <Button asChild>
    <Link to="/teller-desk/mine" search={true}>
      <ClockIcon />
      {m.teller_mine()}
    </Link>
  </Button>
);
export function TellerPage({ canWrite }: { canWrite: boolean }) {
  const session = useDesk();
  if (!session) return <DeskLayout title={m.teller_deposit()} />;
  const { desk } = session;
  return (
    <DeskLayout title={m.teller_deposit()} actions={actions}>
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <DeskCard icon={UserIcon} title={m.teller_student()} className="@5xl:col-span-7">
          {canWrite && !desk.sent ? (
            <DepositForm key={session.unit} session={session} />
          ) : (
            <>
              <h2 className="font-semibold">{desk.sent ? m.teller_sent() : m.teller_today()}</h2>
              <Transactions rows={desk.rows} />
            </>
          )}
        </DeskCard>
        <div className="grid min-w-0 gap-3 @3xl:grid-cols-2 @5xl:col-span-5 @5xl:grid-cols-1">
          <DeskCard icon={ArrowDownLeftIcon} title={m.teller_drawer()}>
            <Money value={desk.sent ? 0 : totals(desk.rows).deposit} size="xl" />
            {desk.sent ? m.teller_pending() : m.teller_due()}
            <CardFooter>
              <CashLink />
            </CardFooter>
          </DeskCard>
          <DeskCard icon={ShoppingBagIcon} title={m.teller_withdraw()} description={m.teller_pin()}>
            <strong className="text-2xl">{desk.pending}</strong>
            <CardFooter>
              <RouteLink className="underline" route="/savings/withdrawals">
                {m.teller_withdraw()}
              </RouteLink>
            </CardFooter>
          </DeskCard>
          {canWrite && !desk.sent && (
            <DeskCard
              icon={ClockIcon}
              title={m.teller_recent()}
              className="@3xl:col-span-2 @5xl:col-span-1"
            >
              <Transactions compact rows={desk.rows.slice(0, 5)} />
            </DeskCard>
          )}
        </div>
      </Block>
    </DeskLayout>
  );
}

function StudentPicker({
  returnToScan,
  students,
  setPick,
}: {
  students: Student[];
  returnToScan: boolean;
  setPick: (pick: { student: Student; qr: boolean }) => void;
}) {
  const [query, setQuery] = useState("");
  const term = query.trim().toLowerCase();
  const matches =
    term.length < 2
      ? []
      : students.filter((s) => (s.name + " " + s.nis).toLowerCase().includes(term));

  return (
    <>
      <button
        ref={returnToScan ? focusScan : undefined}
        type="button"
        className="flex flex-1 flex-col items-center justify-center gap-3 rounded-xl border border-dashed bg-subtle p-5 py-10 hover:bg-muted"
        onClick={() => {
          const student = students[1];
          if (student) setPick({ student, qr: true });
        }}
      >
        <QrCodeIcon className="size-10" />
        <strong>{m.teller_scan()}</strong>
        {m.teller_sim()}
      </button>
      <span className="text-center text-muted-foreground">{m.teller_or()}</span>
      <Input
        aria-label={m.teller_search()}
        placeholder={m.teller_search()}
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {term.length >= 2 && matches.length === 0 && <p aria-live="polite">{m.teller_empty()}</p>}
      {matches.map((student) => (
        <Button
          key={student.nis}
          variant="ghost"
          className="h-auto justify-start py-2 whitespace-normal"
          onClick={() => setPick({ student, qr: false })}
        >
          <Avatar aria-hidden="true" index={student.portrait} />
          {student.name} <Tag>{student.group}</Tag>
        </Button>
      ))}
    </>
  );
}
function focusScan(node: HTMLButtonElement | null) {
  node?.focus();
}
