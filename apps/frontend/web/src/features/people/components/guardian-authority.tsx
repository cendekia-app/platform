import type { GuardianLink } from "@cendekia/api-client/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { editLink } from "../hooks/guardian-api";
import {
  authorityChange,
  authorityDocuments,
  authorityLabel,
  authorityTone,
  documentLabel,
  type AuthorityDocument,
} from "../model/guardian-authority";
import { day } from "../model/student-status";
import { GuardianDialog, type Outcome } from "./guardian-form";

/** Whether the guardian may decide for the child, and what the office saw to know it. Only operators receive it. */
export function AuthorityState({ link }: { link: GuardianLink }) {
  const status = link.authorityStatus;
  if (!status || link.endedAt) return null;
  const seen = status === "verified" || status === "expired" ? link.authorityDocument : undefined;
  return (
    <span className="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
      <Badge tone={authorityTone[status]}>{authorityLabel[status]()}</Badge>
      {seen && link.authorityCheckedAt && (
        <span>
          {m.authority_seen({
            document: documentLabel[seen](),
            date: day(link.authorityCheckedAt),
          })}
        </span>
      )}
      {status === "verified" && link.authorityUntil && (
        <span>{m.authority_until({ date: day(lastDay(link.authorityUntil)) })}</span>
      )}
    </span>
  );
}

const shifted = (date: string, days: number) =>
  formatIsoDate(new Date(Date.parse(date + "T12:00:00+07:00") + days * 86_400_000));
/** The server's end date is the first day without authority; people name the last day with it. */
const lastDay = (until: string) => shifted(until, -1);

type Props = { unit: string; link: GuardianLink; close: (outcome: Outcome) => void };

/** The operator says which original they saw and when. Neither a copy nor the document's number is kept. */
export function CheckAuthority({ unit, link, close }: Props) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const documents = authorityDocuments(link.relationship);
  const [document, setDocument] = useState<AuthorityDocument | undefined>(
    documents.length === 1 ? documents[0] : undefined,
  );
  const [seenOn, setSeenOn] = useState(today);
  const [last, setLast] = useState("");
  const [matches, setMatches] = useState(false);
  const save = useMutation({
    gcTime: 0,
    mutationFn: async () => {
      if (document)
        await editLink(
          unit,
          link,
          authorityChange(link.relationship, {
            document,
            seenOn,
            until: last ? shifted(last, 1) : undefined,
          }),
        );
    },
    onSuccess: () => close("saved"),
  });
  return (
    <GuardianDialog
      title={m.authority_check()}
      note={
        <>
          <strong className="block text-foreground">
            {m.authority_pair({
              guardian: link.guardianName ?? "-",
              student: link.studentName ?? "-",
            })}
          </strong>
          {m.authority_note()}
        </>
      }
      action={m.authority_save()}
      disabled={!document || !seenOn || !matches}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => save.mutate()}
    >
      <Field
        label={m.authority_document()}
        hint={documents.length === 1 ? m.authority_court_only() : undefined}
      >
        <ChoiceGroup
          value={document ?? ""}
          onValueChange={(next) => {
            setDocument(next as AuthorityDocument);
            if (next !== "court_order") setLast("");
            save.reset();
          }}
        >
          {documents.map((key) => (
            <ChoiceItem key={key} value={key}>
              {documentLabel[key]()}
            </ChoiceItem>
          ))}
        </ChoiceGroup>
      </Field>
      <Field label={m.authority_seen_on()}>
        <DatePicker value={seenOn} max={today} onChange={setSeenOn} />
      </Field>
      {document === "court_order" && (
        <Field label={m.authority_last_day()} optional hint={m.authority_last_day_hint()}>
          <DatePicker value={last} min={today} clearable onChange={setLast} />
        </Field>
      )}
      <label className="flex min-h-10 items-start gap-2.5 text-sm">
        <Checkbox
          className="mt-0.5"
          checked={matches}
          onCheckedChange={(checked) => setMatches(checked === true)}
        />
        {m.authority_confirm()}
      </label>
    </GuardianDialog>
  );
}

/** Takes effect at once: the guardian's PIN no longer approves anything for this child. */
export function RevokeAuthority({ unit, link, close }: Props) {
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => editLink(unit, link, { revokeAuthority: true }),
    onSuccess: () => close("saved"),
  });
  return (
    <GuardianDialog
      title={m.authority_revoke()}
      danger
      action={m.authority_revoke()}
      busy={save.isPending}
      error={save.error}
      close={close}
      submit={() => save.mutate()}
      note={
        <>
          <strong className="block text-foreground">
            {m.authority_pair({
              guardian: link.guardianName ?? "-",
              student: link.studentName ?? "-",
            })}
          </strong>
          {m.authority_revoke_note()}
        </>
      }
    >
      {null}
    </GuardianDialog>
  );
}
