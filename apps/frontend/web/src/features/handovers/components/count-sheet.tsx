import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import type { Handover, Manual } from "../model/handover-repository";

export function CountSheet({
  row,
  date,
  close,
  compare,
}: {
  row: Handover;
  date: string;
  close: () => void;
  compare?: ((n: number) => void) | undefined;
}) {
  const [amount, setAmount] = useState(0);
  const steps = [
    m.handover_recorded(),
    m.handover_given(),
    m.handover_counted(),
    m.handover_posted(),
  ];
  const step =
    row.status === "with-teacher"
      ? 0
      : row.status === "to-count"
        ? 1
        : row.status === "posted"
          ? 3
          : 2;
  return (
    <Dialog open onOpenChange={close}>
      <DialogContent size="lg" className="wrap-anywhere">
        <DialogHeader>
          <DialogTitle>{m.handover_title({ code: row.code })}</DialogTitle>
          <DialogDescription>
            {row.teacher}, {date}, {row.at}
          </DialogDescription>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-5 text-sm">
          <div className="flex items-center gap-3">
            <Avatar name={row.teacher} size="lg" />
            <div>
              <p className="text-muted-foreground">{m.handover_recorded()}</p>
              <strong className="text-lg tabular">
                {row.result ? formatRupiah(row.result.amount) : m.handover_hidden()}
              </strong>
            </div>
          </div>
          <ol className="grid grid-cols-4 gap-1.5 text-xs">
            {steps.map((label, i) => (
              <li key={label} aria-current={i === step ? "step" : undefined}>
                <span
                  className={
                    "mb-1.5 block h-1 rounded-full " +
                    (i > step
                      ? "bg-muted"
                      : i === 2 && row.status === "mismatch"
                        ? "bg-warning"
                        : "bg-primary")
                  }
                />
                {label}
              </li>
            ))}
          </ol>
          <p className="text-muted-foreground">{m.handover_demo()}</p>
          {row.status === "to-count" && compare && (
            <form
              className="grid gap-2"
              onSubmit={(e) => {
                e.preventDefault();
                if (amount > 0) compare(amount);
              }}
            >
              <label htmlFor="count">{m.handover_amount()}</label>
              <RupiahInput
                id="count"
                aria-describedby="how"
                value={amount}
                onValueChange={setAmount}
              />
              <p id="how">{m.handover_help()}</p>
              <Button type="submit" variant="primary" disabled={amount <= 0}>
                {m.handover_compare()}
              </Button>
            </form>
          )}
          <Comparison row={row} />
          {compare && row.status !== "posted" && (
            <div className="flex flex-wrap gap-2">
              <p className="w-full text-xs text-muted-foreground">{m.handover_unavailable()}</p>
              {row.status === "with-teacher" ? (
                <Button disabled>{m.handover_remind()}</Button>
              ) : (
                <>
                  <Button disabled>{m.handover_return()}</Button>
                  <Button
                    className="h-auto max-w-full py-2 whitespace-normal"
                    variant="primary"
                    disabled
                  >
                    {m.handover_post({ count: row.savers })}
                  </Button>
                </>
              )}
            </div>
          )}
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}

export function ManualSheet({ close, add }: { close: () => void; add: (input: Manual) => void }) {
  const [amount, setAmount] = useState(0);
  return (
    <Dialog open onOpenChange={close}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.handover_manual()}</DialogTitle>
          <DialogDescription>{m.handover_demo()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <form
            className="grid gap-3 text-sm"
            onSubmit={(e) => {
              e.preventDefault();
              const fields = new FormData(e.currentTarget);
              const code = fields.get("code");
              const teacher = fields.get("teacher");
              const savers = Number(fields.get("savers"));
              if (
                typeof code === "string" &&
                typeof teacher === "string" &&
                code.trim() &&
                teacher.trim() &&
                Number.isSafeInteger(savers) &&
                savers > 0 &&
                amount >= savers
              )
                add({ code, teacher, amount, savers });
            }}
          >
            <Field label={m.handover_code()}>
              <Input name="code" required pattern=".*\S.*" maxLength={20} />
            </Field>
            <Field label={m.handover_name()}>
              <Input name="teacher" required pattern=".*\S.*" maxLength={60} />
            </Field>
            <Field label={m.handover_cash()}>
              <RupiahInput required value={amount} onValueChange={setAmount} />
            </Field>
            <Field label={m.handover_number()}>
              <Input required name="savers" inputMode="numeric" pattern="[1-9][0-9]*" />
            </Field>
            <Button type="submit" variant="primary" disabled={!amount}>
              {m.handover_add()}
            </Button>
          </form>
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}

function Comparison({ row }: { row: Handover }) {
  const result = row.status === "matched" || row.status === "mismatch" ? row.result : null;
  return (
    <>
      <div aria-live="polite">
        {result && (
          <>
            <p>
              {m.handover_amount()} · {formatRupiah(result.counted)}
            </p>
            <p
              className={
                "mt-2 rounded-lg p-3 " +
                (row.status === "matched"
                  ? "bg-success-soft text-success-ink"
                  : "bg-warning-soft text-warning-ink")
              }
            >
              {row.status === "matched"
                ? m.handover_match()
                : m.handover_delta({ amount: formatRupiah(result.counted - result.amount) })}
            </p>
          </>
        )}
      </div>
      {result?.lines && (
        <section>
          <h3>{m.handover_details()}</h3>
          <ul className="divide-y rounded-lg bg-subtle">
            {result.lines.map((line, index) => (
              <li
                key={m.handover_student({ number: index + 1 })}
                className="flex flex-wrap justify-between gap-2 p-2"
              >
                {m.handover_student({ number: index + 1 })}
                <span className="tabular">{formatRupiah(line)}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}
