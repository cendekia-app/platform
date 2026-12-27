import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Facts, Tag, Tags } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowsRightLeftIcon,
  CheckIcon,
  MagnifyingGlassIcon,
  QrCodeIcon,
  XMarkIcon,
} from "@heroicons/react/20/solid";
import {
  ArrowDownLeftIcon,
  ClockIcon,
  PrinterIcon,
  ShoppingBagIcon,
  UserIcon,
} from "@heroicons/react/24/outline";
import { Link } from "@tanstack/react-router";
import { useCallback, useMemo, useState } from "react";

import { Money } from "~/components/dashboard/money";
import { RouteLink } from "~/components/dashboard/route-link";

import { useDesk, type Session } from "../hooks/use-desk";
import { totals, validAmount, type Student, type Transaction } from "../model/teller-repository";
import { CashLink, day, DeskLayout, Transactions } from "./desk-layout";
import { LiveDepositCard } from "./live-deposit-card";
import { RecentReceipts } from "./live-receipts";

const userIcon = <UserIcon />;
const drawerIcon = <ArrowDownLeftIcon />;
const withdrawIcon = <ShoppingBagIcon />;
const clockIcon = <ClockIcon />;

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

function focusAmount(node: HTMLInputElement | null) {
  node?.focus();
}

function focusScan(node: HTMLButtonElement | null) {
  node?.focus();
}

const handoverAction = (
  <Button asChild>
    <Link to="/teller-desk/handover" search={true}>
      <ArrowsRightLeftIcon />
      {m.teller_count()}
    </Link>
  </Button>
);

const actions = (
  <Button variant="secondary" asChild>
    <Link to="/teller-desk/mine" search={true}>
      <ClockIcon />
      {m.teller_mine()}
    </Link>
  </Button>
);

export function TellerPage({
  canWrite,
  canMine,
  canHand,
  canWithdraw,
}: {
  canWrite: boolean;
  canMine?: boolean;
  canHand?: boolean;
  canWithdraw?: boolean;
}) {
  const session = useDesk();
  // Without the demo desk (a real build) the desk runs on the API.
  if (!session) {
    return (
      <DeskLayout title={m.teller_deposit()} actions={canHand && handoverAction}>
        {canWrite ? (
          <Block className="grid items-start gap-3 @4xl:grid-cols-12">
            <div className="@container min-w-0 @4xl:col-span-7">
              <LiveDepositCard />
            </div>
            <div className="min-w-0 @4xl:col-span-5">
              <RecentReceipts canMine={!!canMine} />
            </div>
          </Block>
        ) : null}
      </DeskLayout>
    );
  }
  const { desk } = session;
  return (
    <DeskLayout title={m.teller_deposit()} actions={canMine && actions} sample>
      <Block className="grid gap-3 @5xl:grid-cols-12">
        {canWrite && !desk.sent ? (
          <DepositCard key={session.unit} session={session} />
        ) : (
          <Card className="@5xl:col-span-7">
            <CardHeader
              icon={userIcon}
              title={m.teller_student()}
              description={desk.sent ? m.teller_sent() : m.teller_today()}
            />
            <Transactions rows={desk.rows} />
          </Card>
        )}
        <div className="grid min-w-0 gap-3 @3xl:grid-cols-2 @5xl:col-span-5 @5xl:grid-cols-1">
          <Card>
            <CardHeader
              icon={drawerIcon}
              title={m.teller_drawer()}
              description={desk.sent ? m.teller_sent() : m.teller_unsent()}
            />
            <div className="flex flex-col gap-1 px-5 pt-2 pb-4">
              <Money value={desk.opening + (desk.sent ? 0 : totals(desk.rows).deposit)} size="xl" />
              <span className="text-sm text-muted-foreground">
                {desk.sent ? m.teller_pending() : m.teller_due({ time: desk.due })}
              </span>
            </div>
            {canHand && (
              <CardFooter>
                <CashLink />
              </CardFooter>
            )}
          </Card>
          {canWithdraw && (
            <Card>
              <CardHeader
                icon={withdrawIcon}
                title={m.teller_withdraw()}
                description={m.teller_pin()}
              />
              <div className="flex flex-col gap-1 px-5 pt-2 pb-4">
                <span className="text-2xl font-semibold tabular">{desk.pending}</span>
                <span className="text-sm text-muted-foreground">{m.teller_pin_rule()}</span>
              </div>
              <CardFooter>
                <RouteLink
                  className="w-full text-left transition-colors hover:text-foreground"
                  route="/savings/withdrawals"
                >
                  {m.teller_withdraw()}
                </RouteLink>
              </CardFooter>
            </Card>
          )}
          {canWrite && !desk.sent && (
            <Card className="@3xl:col-span-2 @5xl:col-span-1">
              <CardHeader icon={clockIcon} title={m.teller_recent()} description={m.teller_day()} />
              <Transactions compact rows={desk.rows.slice(0, 5)} />
            </Card>
          )}
        </div>
      </Block>
    </DeskLayout>
  );
}

function ReceiptCard({ receipt, onReset }: { receipt: Transaction; onReset: () => void }) {
  return (
    <Card className="@5xl:col-span-7">
      <CardHeader icon={userIcon} title={m.teller_student()} />
      <div className="flex flex-1 flex-col gap-4 p-5">
        <div aria-live="polite" className="flex flex-col gap-2">
          <h2 className="text-lg font-semibold">{m.teller_receipt()}</h2>
          <Tags items={[receipt.id, receipt.at]} />
          <p className="flex items-center gap-2 text-sm">
            <Avatar aria-hidden="true" name={receipt.name} size="sm" />
            <span className="font-medium text-foreground">{receipt.name}</span>
            <Tag>{receipt.group}</Tag>
          </p>
          <strong className="text-xl tabular">
            <Money value={receipt.amount} size="lg" />
          </strong>
        </div>
      </div>
      <CardFooter actions>
        <Button
          ref={(node) => {
            node?.focus();
          }}
          onClick={() => printReceipt(receipt)}
        >
          <PrinterIcon />
          {m.teller_print()}
        </Button>
        <Button variant="primary" className="ml-auto" onClick={onReset}>
          {m.teller_next()}
        </Button>
      </CardFooter>
    </Card>
  );
}

function StudentSummary({ student }: { student: Student }) {
  return (
    <>
      <div className="flex items-center gap-3">
        <Avatar aria-hidden="true" name={student.name} size="xl" />
        <div className="min-w-0 flex-1">
          <strong className="block truncate text-lg font-semibold text-foreground">
            {student.name}
          </strong>
          <Tags items={[student.group, "NIS " + student.nis]} />
        </div>
        <div className="text-right">
          <div className="text-xs text-muted-foreground">{m.teller_balance()}</div>
          <div
            className={cn(
              "text-base font-semibold tabular",
              student.balance < 25_000 ? "text-warning-ink" : "text-foreground",
            )}
          >
            <Money value={student.balance} />
          </div>
        </div>
      </div>
      <div className="flex flex-col gap-1.5 rounded-lg bg-subtle p-3">
        <div className="flex justify-between text-xs text-muted-foreground">
          <span>{m.teller_canteen()}</span>
          <span className="tabular">
            <span className="font-medium text-foreground">{formatRupiah(student.canteen)}</span>{" "}
            {m.teller_of()} {formatRupiah(student.limit)}
          </span>
        </div>
        <Progress
          size="sm"
          aria-label={m.teller_canteen()}
          value={student.canteen}
          max={student.limit}
        />
      </div>
    </>
  );
}

function DepositCard({ session }: { session: Session }) {
  const { desk } = session;
  const [returnToScan, setReturnToScan] = useState(false);
  const [pick, setPick] = useState<{ student: Student; qr: boolean }>();
  const [amount, setAmount] = useState(0);
  const [receipt, setReceipt] = useState<Transaction>();

  const reset = useCallback(() => {
    setReturnToScan(true);
    setPick(undefined);
    setAmount(0);
    setReceipt(undefined);
  }, []);

  const changeAction = useMemo(
    () => (
      <Button size="xs" variant="ghost" onClick={reset}>
        <XMarkIcon />
        {m.teller_change()}
      </Button>
    ),
    [reset],
  );

  if (receipt) return <ReceiptCard receipt={receipt} onReset={reset} />;

  if (!pick) {
    return (
      <Card className="@5xl:col-span-7">
        <CardHeader icon={userIcon} title={m.teller_student()} />
        <StudentPicker returnToScan={returnToScan} students={desk.students} setPick={setPick} />
      </Card>
    );
  }

  const { student, qr } = pick;
  const valid = validAmount(desk, student, amount);
  const formId = "teller-deposit-form";

  return (
    <Card className="@5xl:col-span-7">
      <CardHeader icon={userIcon} title={m.teller_student()} actions={changeAction} />
      <form
        id={formId}
        className="flex flex-1 flex-col gap-5 p-5"
        onSubmit={(e) => {
          e.preventDefault();
          if (!valid) return;
          const updated = session.deposit({ nis: student.nis, qr, amount });
          if (updated !== desk) setReceipt(updated.rows[0]);
        }}
      >
        <StudentSummary student={student} />
        <Field label={m.teller_amount()}>
          <RupiahInput ref={focusAmount} value={amount} onValueChange={setAmount} />
          <div className="grid grid-cols-2 gap-2 @xl:grid-cols-4">
            {[10000, 20000, 50000, 100000].map((n) => (
              <button
                key={n}
                type="button"
                aria-pressed={amount === n}
                onClick={() => setAmount(n)}
                className={cn(
                  "rounded-lg py-2 text-sm tabular transition-colors",
                  amount === n
                    ? "bg-card text-foreground shadow-focus"
                    : "bg-subtle text-muted-foreground ring-hairline hover:text-foreground",
                )}
              >
                {formatRupiah(n)}
              </button>
            ))}
          </div>
        </Field>
      </form>
      <CardFooter actions>
        <span aria-live="polite" className="text-sm text-muted-foreground">
          {amount && !valid ? (
            <span className="text-warning-ink">{m.teller_limit()}</span>
          ) : (
            <>
              {m.teller_after()}{" "}
              <span className="font-medium text-foreground tabular">
                {formatRupiah(student.balance + amount)}
              </span>
            </>
          )}
        </span>
        <Button type="submit" form={formId} variant="primary" className="ml-auto" disabled={!valid}>
          <CheckIcon />
          {m.teller_record()}
        </Button>
      </CardFooter>
    </Card>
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
    <div className="flex flex-1 flex-col gap-4 p-5">
      <button
        ref={returnToScan ? focusScan : undefined}
        type="button"
        className="flex flex-1 flex-col items-center justify-center gap-3 rounded-xl border border-dashed border-border-strong bg-subtle px-4 py-10 text-center transition-colors hover:bg-muted"
        onClick={() => {
          const student = students[1];
          if (student) setPick({ student, qr: true });
        }}
      >
        <span className="grid size-12 place-items-center rounded-lg bg-card text-foreground shadow-raised">
          <QrCodeIcon className="size-6" />
        </span>
        <strong className="text-sm font-medium text-foreground">{m.teller_scan()}</strong>
        <span className="text-xs text-muted-foreground">{m.teller_sim()}</span>
      </button>
      <div className="flex items-center gap-3 text-xs text-faint-foreground">
        <span className="h-px flex-1 bg-border" />
        {m.teller_or()}
        <span className="h-px flex-1 bg-border" />
      </div>
      <div>
        <div className="relative">
          <MagnifyingGlassIcon
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            className="pl-9"
            aria-label={m.teller_search()}
            placeholder={m.teller_search()}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
        {term.length >= 2 && matches.length === 0 && (
          <p aria-live="polite" className="mt-2 text-xs text-muted-foreground">
            {m.teller_empty()}
          </p>
        )}
        {matches.length > 0 && (
          <ul className="mt-2 flex flex-col gap-0.5 rounded-xl bg-popover p-1 shadow-pop">
            {matches.map((student) => (
              <li key={student.nis}>
                <button
                  type="button"
                  onClick={() => setPick({ student, qr: false })}
                  className="flex w-full items-center gap-3 rounded-lg px-2 py-2 text-left transition-colors hover:bg-muted"
                >
                  <Avatar aria-hidden="true" name={student.name} size="sm" />
                  <span className="min-w-0 flex-1 truncate text-sm text-foreground">
                    {student.name}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    <Facts>{student.group}</Facts>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
