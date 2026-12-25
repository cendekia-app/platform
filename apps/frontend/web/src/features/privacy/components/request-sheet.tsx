import type { DataSubjectRequest } from "@cendekia/api-client/privacy";
import {
  completeDataSubjectRequestBodyNoteMax,
  completeDataSubjectRequestBodyNoteMin,
  refuseDataSubjectRequestBodyNoteMax,
} from "@cendekia/contracts/privacy";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { moveRequest, request, subjectName, type Move } from "../hooks/privacy-api";
import type { Access } from "../model/access";
import {
  due,
  identityChecks,
  isOpen,
  relations,
  requestTypes,
  statuses,
  subjectKinds,
} from "../model/requests";

type Closing = "complete" | "refuse";
const wib = (at: string) => `${formatDateTime(new Date(at))} WIB`;

/** One request in full, with the only steps it can take next. */
export function RequestSheet({
  unit,
  id,
  can,
  onMoved,
  onClose,
}: {
  unit: string;
  id: string;
  can: Access;
  onMoved: () => void;
  onClose: () => void;
}) {
  const cache = useQueryClient();
  const [closing, setClosing] = useState<Closing>();
  const { errors, check, clear } = useFormCheck();
  const query = useQuery({
    queryKey: ["privacy-request", unit, id],
    queryFn: () => request(unit, id),
    gcTime: 0,
  });
  const move = useMutation({
    gcTime: 0,
    mutationFn: (to: Move) => moveRequest(unit, id, to),
    onSuccess: (_, { to }) => {
      toast.success(done[to]());
      setClosing(undefined);
      onMoved();
    },
    // Someone else may have moved it first, so the sheet always shows where it stands now.
    onSettled: () => cache.invalidateQueries({ queryKey: ["privacy-request", unit, id] }),
  });
  const row = query.data;
  const busy = move.isPending;
  return (
    <Sheet open onOpenChange={(visible) => !visible && !busy && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{row ? requestTypes[row.type]() : m.privacy_request()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <ListState query={query} explain={errorMessage}>
            {(found) => <Facts unit={unit} row={found} now={query.dataUpdatedAt} />}
          </ListState>
          {closing && (
            <form
              id="privacy-close"
              noValidate
              autoComplete="off"
              onChange={() => {
                clear();
                move.reset();
              }}
              onSubmit={(event) => {
                event.preventDefault();
                if (!check(event.currentTarget) || busy) return;
                const note = new FormData(event.currentTarget).get("note") as string;
                move.mutate({ to: closing, note: note.trim() });
              }}
            >
              <Field
                label={closing === "complete" ? m.privacy_outcome() : m.privacy_refusal()}
                hint={closing === "complete" ? m.privacy_outcome_hint() : m.privacy_refusal_hint()}
                error={errors.note}
              >
                <Textarea
                  ref={focus}
                  name="note"
                  rows={4}
                  required
                  minLength={completeDataSubjectRequestBodyNoteMin}
                  title={m.privacy_note_short()}
                  maxLength={
                    closing === "complete"
                      ? completeDataSubjectRequestBodyNoteMax
                      : refuseDataSubjectRequestBodyNoteMax
                  }
                  disabled={busy}
                />
              </Field>
            </form>
          )}
          {move.error && (
            <p role="alert" className="text-sm text-destructive-ink">
              {errorMessage(move.error)}
            </p>
          )}
        </SheetBody>
        {row && isOpen(row) && (can.workRequest || can.refuseRequest) && (
          <SheetFooter>
            <Steps
              received={row.status === "received"}
              can={can}
              busy={busy}
              closing={closing}
              onClosing={setClosing}
              onStart={() => move.mutate({ to: "start" })}
            />
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}

function Steps({
  received,
  can,
  busy,
  closing,
  onClosing,
  onStart,
}: {
  received: boolean;
  can: Access;
  busy: boolean;
  closing: Closing | undefined;
  onClosing: (closing?: Closing) => void;
  onStart: () => void;
}) {
  return closing ? (
    <>
      <Button variant="ghost" disabled={busy} onClick={() => onClosing(undefined)}>
        {m.period_cancel()}
      </Button>
      <Button
        className="sm:ml-auto"
        type="submit"
        form="privacy-close"
        variant={closing === "refuse" ? "danger" : "primary"}
        loading={busy}
      >
        {closing === "refuse" ? m.privacy_refuse() : m.privacy_complete()}
      </Button>
    </>
  ) : (
    <>
      {can.refuseRequest && (
        <Button variant="ghost" disabled={busy} onClick={() => onClosing("refuse")}>
          {m.privacy_refuse()}
        </Button>
      )}
      {can.workRequest && (
        <Button
          className="sm:ml-auto"
          variant="primary"
          loading={busy}
          onClick={() => (received ? onStart() : onClosing("complete"))}
        >
          {received ? m.privacy_start() : m.privacy_complete()}
        </Button>
      )}
    </>
  );
}

const done: Record<Move["to"], () => string> = {
  start: m.privacy_started,
  complete: m.privacy_completed,
  refuse: m.privacy_refused,
};
const focus = (note: HTMLTextAreaElement | null) => note?.focus();

function Facts({ unit, row, now }: { unit: string; row: DataSubjectRequest; now: number }) {
  const subject = useQuery({
    queryKey: ["privacy-subject", unit, row.subjectType, row.subjectId],
    queryFn: () => subjectName(unit, row.subjectType, row.subjectId),
    gcTime: 0,
  });
  const left = due(row.dueAt, now);
  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <Badge tone={statuses[row.status].tone}>{statuses[row.status].label()}</Badge>
        {isOpen(row) && <Badge tone={left.tone}>{left.label}</Badge>}
      </div>
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          {
            label: subjectKinds[row.subjectType](),
            value: subject.isError ? m.privacy_name_hidden() : (subject.data ?? "…"),
          },
          { label: m.privacy_requester(), value: relations[row.requesterRelation]() },
          { label: m.privacy_identity(), value: identityChecks[row.identityCheck]() },
          { label: m.privacy_received(), value: wib(row.receivedAt) },
          { label: m.privacy_due_at(), value: wib(row.dueAt) },
          ...(row.closedAt ? [{ label: m.privacy_closed_at(), value: wib(row.closedAt) }] : []),
        ]}
      />
      {row.description && <Words title={m.privacy_description()} text={row.description} />}
      {row.outcome && (
        <Words
          title={row.status === "refused" ? m.privacy_refusal() : m.privacy_outcome()}
          text={row.outcome}
        />
      )}
    </>
  );
}

function Words({ title, text }: { title: string; text: string }) {
  return (
    <section className="flex flex-col gap-1 text-sm">
      <h3 className="font-semibold">{title}</h3>
      <p className="wrap-anywhere whitespace-pre-line text-muted-foreground">{text}</p>
    </section>
  );
}
