import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { ContactlessPaymentIcon } from "@phosphor-icons/react";
import { useEffect, useRef, useState, useMemo } from "react";
import { toast } from "sonner";

import { useCommand } from "~/components/forms/use-command";
import { useRepositories } from "~/providers/repositories";

import { type Holder } from "../model/card";

const icon = <ContactlessPaymentIcon />;
export function ChipDesk({
  unit,
  people,
  group,
  close,
}: {
  unit: string;
  people: readonly Holder[];
  group: string;
  close: () => void;
}) {
  const { pupil, index, total, command, check, errors, input, skip, edit, next } = useChipClass(
    unit,
    people,
  );
  const stop = useMemo(
    () => (
      <Button variant="ghost" disabled={command.busy} onClick={close}>
        {m.gate_chip_stop()}
      </Button>
    ),
    [command.busy, close],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.gate_chip()} actions={stop} />
      <Block>
        <Card>
          <CardHeader
            icon={icon}
            title={group}
            description={
              pupil
                ? m.gate_chip_count({
                    index: formatNumber(index + 1),
                    total: formatNumber(total),
                  })
                : undefined
            }
          />
          <CardBody>
            {pupil ? (
              <form
                key={pupil.cardId}
                autoComplete="off"
                className="grid gap-4 sm:grid-cols-2 sm:items-center"
                noValidate
                onSubmit={(e) => {
                  e.preventDefault();
                  if (check(e.currentTarget) && input.current)
                    command.run({ cardId: pupil.cardId, chip: input.current.value });
                }}
              >
                <div>
                  <h2 className="text-xl font-semibold">{pupil.name}</h2>
                  <p className="text-muted-foreground tabular-nums">{pupil.number}</p>
                </div>
                <Field
                  label={m.gate_chip_label()}
                  hint={errors.chip === m.gate_chip_hint() ? undefined : m.gate_chip_hint()}
                  error={errors.chip ?? command.failure}
                >
                  <Input
                    ref={input}
                    name="chip"
                    title={m.gate_chip_hint()}
                    required
                    maxLength={10}
                    inputMode="numeric"
                    pattern="[0-9]{10}"
                    readOnly={command.busy}
                    onChange={edit}
                  />
                </Field>
                <div className="flex flex-col-reverse gap-2 sm:col-span-2 sm:flex-row sm:justify-end">
                  <Button type="button" variant="ghost" disabled={command.busy} onClick={skip}>
                    {m.gate_chip_skip()}
                  </Button>
                  <Button type="submit" loading={command.busy} variant="primary">
                    <ContactlessPaymentIcon aria-hidden />
                    {m.gate_chip_next()}
                  </Button>
                </div>
              </form>
            ) : (
              <div className="flex flex-wrap items-center justify-between gap-3">
                <output>{total ? m.gate_chip_done() : m.gate_chip_empty()}</output>
                {total > 0 && <Button onClick={() => next(0)}>{m.gate_chip_again()}</Button>}
              </div>
            )}
          </CardBody>
        </Card>
      </Block>
    </Page>
  );
}

function useChipClass(unit: string, people: readonly Holder[]) {
  const { gate } = useRepositories();
  const [order] = useState(() =>
    people.flatMap(({ card, name, number }) =>
      card && !card.blockedReason ? [{ cardId: card.id, name, number }] : [],
    ),
  );
  const [index, next] = useState(0);
  const pupil = order[index];
  const input = useRef<HTMLInputElement>(null);
  const { check, errors, clear } = useFormCheck();
  const command = useCommand<{ cardId: string; chip: string }, unknown>({
    send: (key, row) => gate.link(unit, key, row.cardId, row.chip),
    done: () => {
      toast.success(m.gate_chip_saved());
      next((i) => i + 1);
    },
  });
  useEffect(() => {
    if (pupil && !command.busy) input.current?.focus();
  }, [pupil, command.busy]);
  const skip = () => {
    command.changed();
    clear();
    next((i) => i + 1);
  };
  const edit = () => {
    clear();
    command.changed();
  };
  return { pupil, index, total: order.length, command, check, errors, input, skip, edit, next };
}
