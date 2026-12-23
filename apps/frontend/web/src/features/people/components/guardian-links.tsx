import type { GuardianLink } from "@cendekia/api-client/people";
import {
  endGuardianLinkBodyReasonMax,
  endGuardianLinkBodyReasonMin,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { editLink, endLink } from "../hooks/guardian-api";
import { relationshipLabel } from "../model/guardian";
import { day } from "../model/student-status";
import {
  complete,
  GuardianDialog,
  RelationFields,
  type Outcome,
  type RelationDraft,
} from "./guardian-form";

type Action = "edit" | "end";
type ListProps = {
  unit: string;
  links: readonly GuardianLink[];
  /** The person at the other end of each link: the guardian on a student's page, the child on a guardian's. */
  label: (link: GuardianLink) => string;
  can: { change: boolean; end: boolean };
  /** Whom a new primary replaces, when the page knows. */
  replaces?: string;
  view?: (link: GuardianLink) => ReactNode;
  done: (outcome: Outcome, action: Action) => void;
};

/** Links with their relationship and, for those who may, "Ubah" and "Akhiri". Ended links stay readable. */
export function GuardianLinks({ unit, links, label, can, replaces, view, done }: ListProps) {
  const [open, setOpen] = useState<{ link: GuardianLink; action: Action }>();
  function close(outcome: Outcome) {
    const action = open?.action ?? "edit";
    setOpen(undefined);
    done(outcome, action);
  }
  return (
    <>
      <ul className="divide-y">
        {links.map((row) => (
          <li key={row.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
            <div className="min-w-0 wrap-anywhere">
              <strong>{label(row)}</strong>
              <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                {relationshipLabel[row.relationship]()}
                {row.isPrimary && <Badge>{m.family_primary()}</Badge>}
                {row.endedAt && <span>{m.family_ended_on({ date: day(row.endedAt) })}</span>}
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {view?.(row)}
              {!row.endedAt && can.change && (
                <Button
                  aria-label={m.family_link_edit_named({ name: label(row) })}
                  onClick={() => setOpen({ link: row, action: "edit" })}
                >
                  {m.family_link_edit()}
                </Button>
              )}
              {!row.endedAt && can.end && (
                <Button
                  aria-label={m.family_link_end_named({ name: label(row) })}
                  onClick={() => setOpen({ link: row, action: "end" })}
                >
                  {m.family_link_end()}
                </Button>
              )}
            </div>
          </li>
        ))}
      </ul>
      {open?.action === "edit" && (
        <EditLink unit={unit} link={open.link} replaces={replaces} close={close} />
      )}
      {open?.action === "end" && (
        <EndLink unit={unit} link={open.link} name={label(open.link)} close={close} />
      )}
    </>
  );
}

type LinkProps = { unit: string; link: GuardianLink; close: (outcome: Outcome) => void };

function EditLink({ unit, link, replaces, close }: LinkProps & { replaces?: string }) {
  const [draft, setDraft] = useState<RelationDraft>(link);
  const save = useMutation({
    gcTime: 0,
    mutationFn: async () => {
      if (complete(draft))
        await editLink(unit, link, {
          relationship: draft.relationship,
          isPrimary: draft.isPrimary,
        });
    },
    onSuccess: () => close("saved"),
  });
  const same = draft.relationship === link.relationship && draft.isPrimary === link.isPrimary;
  return (
    <GuardianDialog
      title={m.family_link_edit()}
      action={m.period_save()}
      disabled={same || !complete(draft)}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => save.mutate()}
    >
      <RelationFields
        value={draft}
        replaces={link.isPrimary ? undefined : replaces}
        change={(value) => {
          setDraft(value);
          save.reset();
        }}
      />
    </GuardianDialog>
  );
}

function EndLink({ unit, link, name, close }: LinkProps & { name: string }) {
  const [reason, setReason] = useState("");
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => endLink(unit, link, reason.trim()),
    onSuccess: () => close("saved"),
  });
  return (
    <GuardianDialog
      title={m.family_link_end()}
      danger
      action={m.family_link_end()}
      disabled={reason.trim().length < endGuardianLinkBodyReasonMin}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => save.mutate()}
      note={
        <>
          <strong className="text-foreground">{name}</strong> · {m.family_end_note()}{" "}
          {link.isPrimary && m.family_end_primary()}
        </>
      }
    >
      <Field
        label={m.student_reason()}
        hint={m.student_reason_hint({ count: endGuardianLinkBodyReasonMin })}
      >
        <Input
          required
          maxLength={endGuardianLinkBodyReasonMax}
          value={reason}
          onChange={(e) => {
            setReason(e.target.value);
            save.reset();
          }}
        />
      </Field>
    </GuardianDialog>
  );
}
