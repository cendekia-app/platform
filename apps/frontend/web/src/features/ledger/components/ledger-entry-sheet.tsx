import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Separator } from "@cendekia/ui/components/separator";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Facts, Tag } from "@cendekia/ui/components/tag";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState, type FormEvent } from "react";

import { canReverseEntry, findReversalFor, type LedgerEntry } from "../model/ledger-repository";
import { formatSignedRupiah, LedgerKindBadge } from "./ledger-kind-badge";

export function LedgerEntrySheet({
  entry,
  allRows,
  canAct,
  onClose,
  onReverse,
}: {
  entry: LedgerEntry | null;
  allRows: readonly LedgerEntry[];
  canAct: boolean;
  onClose: () => void;
  onReverse: (entryId: string, reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  const [error, setError] = useState<string | null>(null);

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setReason("");
      setError(null);
      onClose();
    }
  };

  if (!entry) {
    return <Sheet open={false} onOpenChange={handleOpenChange} />;
  }

  const reversal = findReversalFor(allRows, entry.id);
  const reversible = canAct && canReverseEntry(allRows, entry);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!reason.trim()) {
      setError(m.ledger_reverse_reason_required());
      return;
    }
    onReverse(entry.id, reason.trim());
    setReason("");
    setError(null);
    onClose();
  };

  return (
    <Sheet open onOpenChange={handleOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{entry.title}</SheetTitle>
          <SheetDescription>
            {m.ledger_detail_title()} · {entry.day}, {entry.at}
          </SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <LedgerEntryDetails entry={entry} reversal={reversal} />

          {reversible && (
            <>
              <Separator />
              <form id="ledger-reverse-form" onSubmit={handleSubmit} className="space-y-3">
                <h2 className="text-sm font-semibold">{m.ledger_reverse_heading()}</h2>
                <Field
                  label={m.ledger_reverse_reason()}
                  error={error ?? undefined}
                  hint={m.ledger_reverse_demo_note()}
                >
                  <Textarea
                    rows={3}
                    value={reason}
                    placeholder={m.ledger_reverse_reason_placeholder()}
                    onChange={(e) => {
                      setReason(e.target.value);
                      if (error) setError(null);
                    }}
                  />
                </Field>
              </form>
            </>
          )}
        </SheetBody>
        <SheetFooter>
          <Button variant="secondary" onClick={() => handleOpenChange(false)}>
            {m.dialog_close()}
          </Button>
          {reversible && (
            <Button type="submit" form="ledger-reverse-form">
              {m.ledger_reverse_submit()}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function LedgerEntryDetails({
  entry,
  reversal,
}: {
  entry: LedgerEntry;
  reversal: LedgerEntry | undefined;
}) {
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-subtle p-4">
        <div className="space-y-1">
          <div className="text-xs text-muted-foreground">{m.ledger_col_amount()}</div>
          <div className="text-2xl font-semibold tracking-tight tabular">
            {formatSignedRupiah(entry.amount)}
          </div>
        </div>
        <LedgerKindBadge kind={entry.kind} />
      </div>

      <dl className="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-xs text-muted-foreground">{m.ledger_detail_reference()}</dt>
          <dd className="mt-0.5 font-medium tabular">{entry.id}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{m.ledger_detail_account()}</dt>
          <dd className="mt-0.5 font-medium">{entry.account}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{m.ledger_col_recorded_by()}</dt>
          <dd className="mt-1 flex items-center gap-2 font-medium">
            <Avatar name={entry.by} size="sm" />
            <span>{entry.by}</span>
          </dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{m.ledger_col_description()}</dt>
          <dd className="mt-0.5 text-muted-foreground">
            <Facts>{entry.detail}</Facts>
          </dd>
        </div>
      </dl>

      {entry.reversesId && (
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          <span>{m.ledger_detail_reverses()}</span>
          <Tag>{entry.reversesId}</Tag>
        </div>
      )}

      {reversal && (
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          <Tag>{m.ledger_detail_reversed_by({ id: reversal.id })}</Tag>
        </div>
      )}

      <p className="rounded-lg bg-muted/60 px-3 py-2 text-xs text-muted-foreground">
        {m.ledger_append_only_note()}
      </p>
    </>
  );
}
