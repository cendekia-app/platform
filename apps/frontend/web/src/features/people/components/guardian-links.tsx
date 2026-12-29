import type { GuardianLink } from "@cendekia/api-client/people";
import {
  endGuardianLinkBodyReasonMax,
  endGuardianLinkBodyReasonMin,
} from "@cendekia/contracts/people";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Tag } from "@cendekia/ui/components/tag";
import { DotsThreeIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { editLink, endLink } from "../hooks/guardian-api";
import { relationshipLabel } from "../model/guardian";
import { AuthorityState, CheckAuthority, RevokeAuthority } from "./guardian-authority";
import {
  complete,
  GuardianDialog,
  RelationFields,
  type Outcome,
  type RelationDraft,
} from "./guardian-form";
import { focus } from "./waiting";

type Action = "edit" | "end" | "check" | "revoke";
type ListProps = {
  unit: string;
  links: readonly GuardianLink[];
  /** The person at the other end of each link: the guardian on a student's page, the child on a guardian's. */
  label: (link: GuardianLink) => string;
  can: { change: boolean; end: boolean };
  /** Whom a new primary replaces, when the page knows. */
  replaces?: string;
  /** The guardian whose row takes focus, after their page closed. */
  focused?: string;
  open?: (link: GuardianLink) => void;
  done: (outcome: Outcome, action: Action) => void;
};

/** Links with their relationship and, for those who may, a menu to change or end one. Ended links stay readable. */
export function GuardianLinks(props: ListProps) {
  const { unit, links, label, can, replaces, focused, open, done } = props;
  const [acting, act] = useState<{ link: GuardianLink; action: Action }>();
  function close(outcome: Outcome) {
    const action = acting?.action ?? "edit";
    act(undefined);
    done(outcome, action);
  }
  return (
    <>
      <ul className="divide-y px-5">
        {links.map((row) => (
          <li key={row.id} className="flex items-center gap-3 py-3">
            <Avatar name={label(row)} aria-hidden />
            <div className="min-w-0 flex-1 text-sm">
              {open && !row.endedAt ? (
                <button
                  ref={row.guardianId === focused ? focus : undefined}
                  type="button"
                  aria-label={m.student_open_named({ name: label(row) })}
                  className="rounded-sm text-left font-medium outline-none hover:underline focus-visible:shadow-focus pointer-coarse:min-h-11"
                  onClick={() => open(row)}
                >
                  {label(row)}
                </button>
              ) : (
                <span className="font-medium">{label(row)}</span>
              )}
              <span className="mt-1 flex flex-wrap items-center gap-1">
                <Tag>{relationshipLabel[row.relationship]()}</Tag>
                {row.endedAt && <Tag>{m.family_ended_on({ date: formatDate(row.endedAt) })}</Tag>}
                {row.isPrimary && <Badge tone="info">{m.family_primary()}</Badge>}
              </span>
              <AuthorityState link={row} />
              {can.change && pending(row) && (
                <Button
                  size="sm"
                  className="mt-2"
                  aria-label={m.authority_check_named({ name: label(row) })}
                  onClick={() => act({ link: row, action: "check" })}
                >
                  {m.authority_check()}
                </Button>
              )}
            </div>
            {!row.endedAt && (can.change || can.end) && (
              <Menu>
                <MenuTrigger asChild>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={m.family_link_options({ name: label(row) })}
                  >
                    <DotsThreeIcon weight="bold" aria-hidden />
                  </Button>
                </MenuTrigger>
                <MenuContent align="end">
                  {can.change && (
                    <MenuItem onSelect={() => act({ link: row, action: "edit" })}>
                      {m.family_link_edit()}
                    </MenuItem>
                  )}
                  {can.change && row.authorityStatus === "verified" && (
                    <>
                      <MenuItem onSelect={() => act({ link: row, action: "check" })}>
                        {m.authority_check_again()}
                      </MenuItem>
                      <MenuItem tone="danger" onSelect={() => act({ link: row, action: "revoke" })}>
                        {m.authority_revoke()}
                      </MenuItem>
                    </>
                  )}
                  {can.end && (
                    <MenuItem tone="danger" onSelect={() => act({ link: row, action: "end" })}>
                      {m.family_link_end()}
                    </MenuItem>
                  )}
                </MenuContent>
              </Menu>
            )}
          </li>
        ))}
      </ul>
      {acting?.action === "edit" && (
        <EditLink unit={unit} link={acting.link} replaces={replaces} close={close} />
      )}
      {acting?.action === "check" && (
        <CheckAuthority unit={unit} link={acting.link} close={close} />
      )}
      {acting?.action === "revoke" && (
        <RevokeAuthority unit={unit} link={acting.link} close={close} />
      )}
      {acting?.action === "end" && (
        <EndLink unit={unit} link={acting.link} name={label(acting.link)} close={close} />
      )}
    </>
  );
}

const pending = (link: GuardianLink) =>
  !link.endedAt && !!link.authorityStatus && link.authorityStatus !== "verified";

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
          <strong className="block text-foreground">{name}</strong>
          {m.family_end_note()} {link.isPrimary && m.family_end_primary()}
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
