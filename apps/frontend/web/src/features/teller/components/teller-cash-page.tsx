import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Field } from "@cendekia/ui/components/field";
import { Block } from "@cendekia/ui/components/page";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { ArrowsRightLeftIcon, MinusIcon, PlusIcon } from "@heroicons/react/20/solid";
import { BanknotesIcon, ClockIcon, ScaleIcon } from "@heroicons/react/24/outline";
import { useState } from "react";

import { Money } from "~/components/dashboard/money";

import { useDesk, type Session } from "../hooks/use-desk";
import { counted, notes, totals, type Counts } from "../model/teller-repository";
import { DeskLayout } from "./desk-layout";

const banknotesIcon = <BanknotesIcon />;
const scaleIcon = <ScaleIcon />;
const clockIcon = <ClockIcon />;

export function TellerCashPage({ canWrite }: { canWrite: boolean }) {
  const session = useDesk();
  return (
    <DeskLayout title={m.teller_cash()} due={session?.desk.due} sample={!!session}>
      {session && <Drawer key={session.unit} session={session} canWrite={canWrite} />}
    </DeskLayout>
  );
}

function Drawer({ session, canWrite }: { session: Session; canWrite: boolean }) {
  const { desk } = session;
  const [counts, setCounts] = useState<Counts>({
    100000: 3,
    50000: 4,
    20000: 2,
    10000: 1,
    5000: 1,
  });
  const cash = totals(desk.rows).deposit;
  const expected = desk.opening + cash;
  const total = counted(counts);
  const diff = Number.isSafeInteger(total) ? total - expected : Number.NaN;
  const edit = canWrite && !desk.sent;

  return (
    <Block className="grid gap-3 @5xl:grid-cols-12">
      <Card className="@5xl:col-span-7">
        <CardHeader
          icon={banknotesIcon}
          title={m.teller_notes()}
          description={m.teller_denomination()}
        />
        {edit ? (
          <>
            <ul className="flex flex-col p-3">
              {notes.map((n) => {
                const count = counts[n] ?? 0;
                const value = formatRupiah(n);
                return (
                  <li
                    key={n}
                    className="flex flex-wrap items-center gap-3 rounded-lg px-2 py-2 hover:bg-subtle"
                  >
                    <span className="w-24 text-sm font-medium tabular">{value}</span>
                    <div className="flex items-center rounded-md bg-card shadow-control">
                      <button
                        type="button"
                        aria-label={m.teller_minus({ value })}
                        disabled={!count}
                        onClick={() => setCounts({ ...counts, [n]: count - 1 })}
                        className="grid size-7 place-items-center text-muted-foreground transition-colors hover:text-foreground disabled:opacity-40"
                      >
                        <MinusIcon className="size-3.5" />
                      </button>
                      <span className="w-9 text-center text-sm font-medium tabular">{count}</span>
                      <button
                        type="button"
                        aria-label={m.teller_plus({ value })}
                        onClick={() => setCounts({ ...counts, [n]: count + 1 })}
                        className="grid size-7 place-items-center text-muted-foreground transition-colors hover:text-foreground"
                      >
                        <PlusIcon className="size-3.5" />
                      </button>
                    </div>
                    <span className="text-xs text-faint-foreground">{m.teller_sheets()}</span>
                    <span className="ml-auto text-sm font-medium tabular">
                      {formatRupiah(n * count)}
                    </span>
                  </li>
                );
              })}
            </ul>
            <div className="px-5 pb-4">
              <Field label={m.teller_coins()}>
                <RupiahInput
                  value={counts[1] ?? 0}
                  onValueChange={(v) => setCounts({ ...counts, 1: v })}
                />
              </Field>
            </div>
            <CardFooter actions>
              <span aria-live="polite" className="text-sm text-muted-foreground">
                {m.teller_counted()}{" "}
                <span className="font-medium text-foreground tabular">
                  {Number.isSafeInteger(total) ? <Money value={total} /> : m.teller_limit()}
                </span>
              </span>
              <Button
                variant="primary"
                className="ml-auto"
                disabled={diff !== 0 || !cash}
                onClick={() => session.handover(counts)}
              >
                <ArrowsRightLeftIcon />
                {m.teller_hand()}
              </Button>
            </CardFooter>
          </>
        ) : (
          <div className="p-5">
            <p aria-live="polite" className="text-sm text-muted-foreground">
              {desk.sent
                ? m.teller_sent() + " · " + m.teller_pending()
                : m.teller_due({ time: desk.due })}
            </p>
          </div>
        )}
      </Card>
      <div className="grid content-start gap-3 @3xl:grid-cols-2 @5xl:col-span-5 @5xl:grid-cols-1">
        <ExpectedCard desk={desk} cash={cash} expected={expected} diff={diff} />
        <Previous desk={desk} />
      </div>
    </Block>
  );
}

function ExpectedCard({
  desk,
  cash,
  expected,
  diff,
}: {
  desk: Session["desk"];
  cash: number;
  expected: number;
  diff: number;
}) {
  return (
    <Card>
      <CardHeader icon={scaleIcon} title={m.teller_expected()} />
      <dl className="divide-y px-5 text-sm">
        <div className="flex justify-between py-2.5">
          <dt className="text-muted-foreground">{m.teller_opening()}</dt>
          <dd className="tabular">{formatRupiah(desk.opening)}</dd>
        </div>
        <div className="flex justify-between py-2.5">
          <dt className="text-muted-foreground">{m.teller_deposits()}</dt>
          <dd className="tabular">{formatRupiah(cash)}</dd>
        </div>
        <div className="flex justify-between py-2.5 font-medium">
          <dt>{m.teller_total()}</dt>
          <dd className="tabular">{formatRupiah(desk.sent ? desk.opening : expected)}</dd>
        </div>
      </dl>
      <CardFooter>
        {desk.sent ? (
          <Badge>{m.teller_pending()}</Badge>
        ) : !Number.isSafeInteger(diff) ? (
          m.teller_limit()
        ) : diff === 0 ? (
          <Badge tone="success">{m.teller_match()}</Badge>
        ) : (
          <Badge tone="warning">
            {diff > 0 ? m.teller_over() : m.teller_under()} {formatRupiah(Math.abs(diff))}
          </Badge>
        )}
        <span className="truncate">
          {m.teller_send()}: {formatRupiah(cash)}
        </span>
      </CardFooter>
    </Card>
  );
}

function Previous({ desk }: { desk: Session["desk"] }) {
  return (
    <Card>
      <CardHeader icon={clockIcon} title={m.teller_previous()} />
      <DataList
        columns={[
          { label: "Hari", main: true },
          { label: m.teller_deposit(), width: "w-14", align: "right", hide: "@md" },
          { label: "Diterima", width: "w-14", hide: "@lg" },
          { label: "Status", width: "w-28" },
          { label: m.teller_value(), width: "w-24", align: "right", strong: true },
        ]}
        rows={desk.previous.map((h) => {
          const status = h.repaid
            ? m.teller_fixed({ amount: formatRupiah(h.repaid) })
            : m.teller_match();
          return {
            key: h.day,
            tone: h.repaid ? ("warning" as const) : undefined,
            cells: [
              <span key="day" className="truncate">
                {formatDate(new Date(h.day), { month: "short" })}
              </span>,
              h.count,
              h.at,
              <Badge
                key="status"
                tone={h.repaid ? "warning" : "success"}
                title={status}
                className="max-w-full overflow-hidden"
              >
                <span className="truncate">{status}</span>
              </Badge>,
              formatRupiah(h.amount),
            ],
          };
        })}
      />
    </Card>
  );
}
