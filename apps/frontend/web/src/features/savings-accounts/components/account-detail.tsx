import type { SavingsAccount, BlockSavingsCardRequestReason } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { ErrorState } from "~/components/states/error-state";
import { openPdf } from "~/lib/open-pdf";

import type { AccountCommands } from "../model/live-actions";
import {
  allowedActions,
  validPeriod,
  type AccountRights,
  type Action,
} from "../model/live-actions";

type DetailProps = {
  commands: AccountCommands;
  account: SavingsAccount;
  unit?: string;
  rights?: AccountRights;
};

export function OpenAccount({
  unit,
  onOpen,
  commands,
}: {
  commands: AccountCommands;
  unit?: string;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [student, setStudent] = useState("");
  const [key, setKey] = useState("");
  const create = useMutation({
    mutationFn: () => commands.create(student.trim(), unit, key),
    onSuccess: (id) => {
      setKey("");
      setStudent("");
      onOpen(id);
      void client.invalidateQueries({ queryKey: ["savings-accounts", "live"] });
    },
  });
  return (
    <Card className="space-y-3 p-5">
      <Field label={m.savings_accounts_pupil()}>
        <Input
          value={student}
          disabled={!!key}
          onChange={(e) => {
            create.reset();
            setStudent(e.target.value);
          }}
        />
      </Field>
      {key ? (
        <div className="space-y-2">
          <p>
            {m.savings_accounts_review()} {student}
          </p>
          <Button loading={create.isPending} onClick={() => create.mutate()}>
            {m.savings_accounts_confirm()}
          </Button>
          <Button
            variant="ghost"
            disabled={create.isPending}
            onClick={() => {
              create.reset();
              setKey("");
            }}
          >
            {m.savings_accounts_cancel()}
          </Button>
        </div>
      ) : (
        <Button disabled={!student.trim()} onClick={() => setKey(crypto.randomUUID())}>
          {m.savings_accounts_new()}
        </Button>
      )}
      {create.isError && <p role="alert">{m.savings_accounts_retry()}</p>}
      {create.isSuccess && <output>{m.savings_accounts_saved()}</output>}
    </Card>
  );
}

export function AccountDetail(props: DetailProps) {
  const { account, rights } = props;
  return (
    <div className="space-y-4">
      <p>
        {m.savings_accounts_pending()}{" "}
        {account.pendingAmount !== undefined
          ? formatRupiah(account.pendingAmount)
          : m.savings_movement_pending()}
      </p>
      {account.frozenReason && <p>{account.frozenReason}</p>}
      {rights && (
        <>
          <Controls {...props} rights={rights} />
          <Documents {...props} />
        </>
      )}
      <Movements key={account.id} {...props} />
    </div>
  );
}

function Controls({ commands, unit, account, rights }: DetailProps & { rights: AccountRights }) {
  const client = useQueryClient();
  const [request, setRequest] = useState<{
    action: Action;
    key: string;
    snapshot: SavingsAccount;
  }>();
  const [reason, setReason] = useState("");
  const [blockReason, setBlockReason] = useState<BlockSavingsCardRequestReason>("lost");
  const refresh = () => client.invalidateQueries({ queryKey: ["savings-accounts"] });
  const save = useMutation({
    mutationFn: (selection: { action: Action; key: string; snapshot: SavingsAccount }) =>
      commands.applyAction(selection.snapshot, unit, { ...selection, reason, blockReason }),
    onSuccess: () => {
      setRequest(undefined);
      void refresh();
    },
    onError: () => {
      void refresh();
    },
  });
  const labels = {
    freeze: m.savings_accounts_freeze(),
    reopen: m.savings_accounts_reopen(),
    close: m.savings_accounts_close(),
    block: m.savings_accounts_block(),
    issue: m.savings_accounts_issue(),
    replace: m.savings_accounts_replace(),
  };
  const actions = allowedActions(account, rights);
  return (
    <div className="space-y-3">
      {rights.status && rights.treasurer && account.status === "active" && (
        <p>{m.savings_accounts_close_hint()}</p>
      )}
      {request && actions.includes(request.action) ? (
        <div className="space-y-3 rounded-xl bg-subtle p-4">
          <p>
            {labels[request.action]} · {account.studentName ?? account.studentId}
          </p>
          <p>{m.savings_accounts_review()}</p>
          {request.action === "freeze" && (
            <Field
              label={m.savings_accounts_reason_label()}
              hint={m.savings_accounts_reason_live()}
            >
              <Input value={reason} maxLength={500} onChange={(e) => setReason(e.target.value)} />
            </Field>
          )}
          {request.action === "block" && (
            <Field label={m.savings_accounts_reason_label()}>
              <select
                aria-label={m.savings_accounts_reason_label()}
                className="min-h-11 rounded-md border p-2"
                value={blockReason}
                onChange={(e) => setBlockReason(e.target.value as BlockSavingsCardRequestReason)}
              >
                <option value="lost">{m.savings_accounts_lost()}</option>
                <option value="damaged">{m.savings_accounts_damaged()}</option>
                <option value="misuse">{m.savings_accounts_misuse()}</option>
              </select>
            </Field>
          )}
          <Button
            loading={save.isPending}
            disabled={request.action === "freeze" && reason.trim().length < 10}
            onClick={() => save.mutate(request)}
          >
            {m.savings_accounts_confirm()}
          </Button>
          <Button
            variant="ghost"
            disabled={save.isPending}
            onClick={() => {
              save.reset();
              setRequest(undefined);
            }}
          >
            {m.savings_accounts_cancel()}
          </Button>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          {actions.map((action) => (
            <Button
              key={action}
              variant="secondary"
              className="h-auto min-h-11 whitespace-normal"
              onClick={() => {
                save.reset();
                setRequest({ action, snapshot: account, key: crypto.randomUUID() });
                setReason("");
                setBlockReason("lost");
              }}
            >
              {labels[action]}
            </Button>
          ))}
        </div>
      )}
      {save.isError && <p role="alert">{m.savings_accounts_retry()}</p>}
      {save.isSuccess && (
        <output>{save.data ? m.savings_accounts_saved() : m.savings_accounts_changed()}</output>
      )}
    </div>
  );
}

function Documents({ commands, unit, account, rights }: DetailProps) {
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const print = useMutation({
    mutationFn: async (kind: "sheet" | "passbook") => {
      if (kind === "sheet" && account.classGroupId) {
        const response = await commands.sheet(account.classGroupId, unit);
        openPdf(response, "kartu.pdf");
      } else if (kind === "passbook" && validPeriod(from, to)) {
        const response = await commands.passbook(account.id, from, to, unit);
        openPdf(response, "tabungan.pdf");
      }
    },
  });
  return (
    <div className="space-y-3">
      {rights?.sheet && rights.treasurer && account.classGroupId && (
        <Button
          className="h-auto min-h-11 whitespace-normal"
          disabled={print.isPending}
          onClick={() => print.mutate("sheet")}
        >
          {m.savings_accounts_sheet()}
        </Button>
      )}
      {rights?.passbook && (
        <fieldset className="flex flex-wrap items-end gap-3">
          <legend>{m.savings_accounts_period()}</legend>
          <Field label={m.savings_accounts_from()}>
            <Input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
          </Field>
          <Field label={m.savings_accounts_to()}>
            <Input type="date" value={to} min={from} onChange={(e) => setTo(e.target.value)} />
          </Field>
          <Button
            disabled={!validPeriod(from, to) || print.isPending}
            onClick={() => print.mutate("passbook")}
          >
            {m.savings_accounts_print_passbook()}
          </Button>
        </fieldset>
      )}
      {print.isError && <p role="alert">{m.savings_accounts_print_failed()}</p>}
    </div>
  );
}

function Movements({ commands, account, unit }: DetailProps) {
  const [pages, setPages] = useState<string[]>([]);
  const cursor = pages.at(-1);
  const history = useQuery({
    queryKey: ["savings-accounts", "movements", unit, account.id, cursor],
    queryFn: () => commands.history(account.id, cursor, unit),
  });
  if (history.isError) return <ErrorState onRetry={() => void history.refetch()} />;
  if (!history.data) return <output>{m.savings_accounts_lookup_loading()}</output>;
  const { items, nextCursor } = history.data;
  return (
    <section className="space-y-3">
      <h2 className="font-semibold">{m.savings_accounts_movements()}</h2>
      {!items.length && <p>{m.savings_accounts_empty_moves()}</p>}
      {items.map((row) => (
        <div className="border-t pt-2 text-sm" key={row.id}>
          <p>
            {row.postedOn} · {m[`savings_accounts_${row.kind}`]()}{" "}
            {row.channel && m[`savings_accounts_${row.channel}`]()}
          </p>
          <p>
            {row.recordedByName} {row.receiptNumber}
          </p>
          <p className="tabular">
            {formatRupiah(row.amount)} · {m.savings_accounts_col_balance()}{" "}
            {formatRupiah(row.balanceAfter)}
          </p>
        </div>
      ))}
      {cursor && (
        <Button onClick={() => setPages(pages.slice(0, -1))}>{m.savings_accounts_back()}</Button>
      )}
      {nextCursor && (
        <Button onClick={() => setPages([...pages, nextCursor])}>
          {m.savings_accounts_more()}
        </Button>
      )}
    </section>
  );
}
