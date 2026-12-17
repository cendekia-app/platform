import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Tag } from "@cendekia/ui/components/tag";
import { BanknotesIcon, ScaleIcon, ClockIcon } from "@heroicons/react/24/outline";
import { MinusIcon, PlusIcon } from "@heroicons/react/24/outline";
import { useState } from "react";

import { Money } from "~/components/dashboard/money";
import { Block } from "~/components/page/page";

import { useDesk, type Session } from "../hooks/use-desk";
import { counted, notes, totals, type Counts } from "../model/teller-repository";
import { DeskCard, CardFooter } from "./desk-card";
import { DeskLayout } from "./desk-layout";

export function TellerCashPage({ canWrite }: { canWrite: boolean }) {
  const session = useDesk();
  return (
    <DeskLayout title={m.teller_cash()}>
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
  const diff = total - expected;
  const edit = canWrite && !desk.sent;
  return (
    <Block className="grid gap-3 @5xl:grid-cols-12">
      <DeskCard icon={BanknotesIcon} title={m.teller_notes()} className="@5xl:col-span-7">
        {edit ? (
          <>
            <ul className="divide-y">
              {notes.map((n) => {
                const count = counts[n] ?? 0;
                const value = formatRupiah(n);
                return (
                  <li
                    key={n}
                    className="flex flex-wrap items-center justify-between gap-2 py-2 tabular"
                  >
                    <span className="w-24">{value}</span>
                    <div className="flex flex-wrap items-center gap-2">
                      <Button
                        size="icon"
                        aria-label={m.teller_minus({ value })}
                        disabled={!count}
                        onClick={() => setCounts({ ...counts, [n]: count - 1 })}
                      >
                        <MinusIcon />
                      </Button>
                      <span>
                        {count} {m.teller_sheets()}
                      </span>
                      <Button
                        size="icon"
                        aria-label={m.teller_plus({ value })}
                        onClick={() => setCounts({ ...counts, [n]: count + 1 })}
                      >
                        <PlusIcon />
                      </Button>
                    </div>
                    <span className="ms-auto w-full text-end font-medium @xl:w-auto">
                      {formatRupiah(n * count)}
                    </span>
                  </li>
                );
              })}
            </ul>
            <Field label={m.teller_coins()}>
              <RupiahInput
                value={counts[1] ?? 0}
                onValueChange={(v) => setCounts({ ...counts, 1: v })}
              />
            </Field>
            <CardFooter>
              <div aria-live="polite">
                {m.teller_counted()} ·{" "}
                {Number.isSafeInteger(total) ? <Money value={total} /> : m.teller_limit()}
                <p className={diff ? "text-warning-ink" : "text-success-ink"}>
                  {diff === 0
                    ? m.teller_match()
                    : (diff > 0 ? m.teller_over() : m.teller_under()) +
                      " " +
                      formatRupiah(Math.abs(diff))}
                </p>
              </div>
              <Button
                variant="primary"
                className="h-auto max-w-full py-2 whitespace-normal"
                disabled={diff !== 0 || !cash}
                onClick={() => session.handover(counts)}
              >
                {m.teller_hand()}
              </Button>
            </CardFooter>
          </>
        ) : (
          <p aria-live="polite">
            {desk.sent ? m.teller_sent() + " · " + m.teller_pending() : m.teller_due()}
          </p>
        )}
      </DeskCard>
      <div className="grid content-start gap-3 @5xl:col-span-5">
        <DeskCard icon={ScaleIcon} title={m.teller_expected()}>
          <dl className="divide-y">
            {[
              [m.teller_opening(), formatRupiah(desk.opening)],
              [m.teller_deposits(), formatRupiah(cash)],
              [m.teller_total(), formatRupiah(desk.sent ? desk.opening : expected)],
              [m.teller_send(), formatRupiah(cash)],
            ].map(([label, value]) => (
              <div key={label} className="flex flex-wrap justify-between gap-2 py-2">
                <dt>{label}</dt>
                <dd className="font-medium tabular">{value}</dd>
              </div>
            ))}
          </dl>
        </DeskCard>
        <Previous desk={desk} />
      </div>
    </Block>
  );
}

function Previous({ desk }: { desk: Session["desk"] }) {
  return (
    <DeskCard icon={ClockIcon} title={m.teller_previous()}>
      <ul className="divide-y">
        {desk.previous.map((h) => (
          <li key={h.day} className="flex flex-wrap justify-between gap-2 py-3">
            <div>
              {formatDate(new Date(h.day), { month: "short" })} <Tag>{h.at}</Tag>
              <p className="text-muted-foreground">
                {h.count} {m.teller_deposit()}
              </p>
            </div>
            <div className="text-end tabular">
              {formatRupiah(h.amount)}
              <p className={h.repaid ? "text-warning-ink" : "text-success-ink"}>
                {h.repaid ? m.teller_fixed() : m.teller_match()}
              </p>
            </div>
          </li>
        ))}
      </ul>
    </DeskCard>
  );
}
