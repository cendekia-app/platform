import type { AuditEntry } from "@cendekia/api-client/audit";
import { formatDateTime } from "@cendekia/i18n";
import { actionName } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { ArrowRightIcon } from "@heroicons/react/16/solid";

import { shownChanges, type PolicyWords, type whoDid } from "../model/describe";

/** One entry in full: who, when, from where, and every value before and after. */
export function EntrySheet({
  entry,
  who,
  policy,
  onRecord,
  onClose,
}: {
  entry: AuditEntry;
  who: ReturnType<typeof whoDid>;
  policy: PolicyWords;
  /** Narrows the log to this record; left out when it already is. */
  onRecord?: (id: string) => void;
  onClose: () => void;
}) {
  const target = entry.targetId;
  // A policy's note is its key, which its change already names.
  const note = entry.action.startsWith("setting.") ? undefined : entry.note;
  const changes = shownChanges(entry, policy);
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{actionName(entry.action)}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <FactGrid
            className="@lg:grid-cols-1"
            items={[
              {
                label: m.console_audit_actor(),
                value: who.role ? `${who.name} (${who.role})` : who.name,
              },
              {
                label: m.console_time(),
                value: `${formatDateTime(new Date(entry.occurredAt))} WIB`,
              },
              ...(entry.sourceIp ? [{ label: m.audit_source_ip(), value: entry.sourceIp }] : []),
              ...(note ? [{ label: m.console_note(), value: note }] : []),
              { label: m.console_audit_number(), value: entry.seq },
            ]}
          />
          {changes.length > 0 && <Changes changes={changes} />}
        </SheetBody>
        {target && onRecord && (
          <SheetFooter>
            <Button
              onClick={() => {
                onRecord(target);
                onClose();
              }}
            >
              {m.audit_same_record()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Changes({ changes }: { changes: ReturnType<typeof shownChanges> }) {
  return (
    <section className="flex flex-col gap-1">
      <h3 className="text-sm font-semibold">{m.console_audit_changes()}</h3>
      <ul className="divide-y text-sm">
        {changes.map(({ key, field, hidden, old, new: next }) => (
          <li key={key} className="grid gap-1 py-2.5">
            <span className="font-medium">{field}</span>
            {hidden ? (
              <span className="text-muted-foreground">{m.console_audit_secret()}</span>
            ) : (
              <span className="flex flex-wrap items-baseline gap-x-2 gap-y-1 wrap-anywhere">
                {old !== undefined && (
                  <>
                    <span className="text-muted-foreground line-through decoration-border">
                      <span className="sr-only">{m.policy_old()}: </span>
                      {old}
                    </span>
                    <ArrowRightIcon
                      className="size-3.5 self-center text-faint-foreground"
                      aria-hidden
                    />
                  </>
                )}
                <span>
                  <span className="sr-only">{m.policy_new()}: </span>
                  {next ?? "–"}
                </span>
              </span>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
