import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { type Access, openStep } from "../model/portal-access";
import { GuardianDialog } from "./guardian-form";

/** Whether somebody can sign in, or until when their invitation is open. */
export function AccessState({ access: { link, invitation } }: { access: Access }) {
  const step = openStep({ link, invitation });
  return (
    <p className="flex flex-wrap items-center gap-x-2 gap-y-1 pb-2 text-sm text-muted-foreground">
      {link ? (
        <>
          <Badge tone="success">{m.portal_access_active()}</Badge>
          {m.portal_access_since({ date: formatDate(new Date(link.linkedAt)) })}
        </>
      ) : step === "invited" && invitation ? (
        <>
          <Badge tone="warning">{m.entry_pending()}</Badge>
          {m.portal_access_sent_to({
            email: invitation.maskedEmail,
            date: formatDate(new Date(invitation.expiresAt)),
          })}
        </>
      ) : (
        <Badge tone="neutral">{m.portal_access_none()}</Badge>
      )}
    </p>
  );
}

type InviteDialogProps = {
  title: string;
  note: string;
  label: string;
  hint?: string;
  address?: string;
  /** Sending again with the same key never makes a second invitation. */
  send: (email: string, key: string) => Promise<void>;
  close: (done?: string) => void;
};

/** Asks for the address an invitation goes to. */
export function InviteDialog(props: InviteDialogProps) {
  const { title, note, label, hint, address = "", close } = props;
  const [email, setEmail] = useState(address);
  const [wrong, setWrong] = useState(false);
  const [key, setKey] = useState(() => crypto.randomUUID());
  const send = useMutation({
    gcTime: 0,
    mutationFn: () => props.send(email.trim(), key),
    onSuccess: () => close(m.entry_invited()),
  });
  return (
    <GuardianDialog
      title={title}
      note={note}
      action={m.entry_invite_send()}
      busy={send.isPending}
      error={send.error}
      close={() => close()}
      submit={() => {
        const complete = /^\S+@\S+\.\S+$/.test(email.trim());
        setWrong(!complete);
        if (complete) send.mutate();
      }}
    >
      <Field label={label} hint={hint} error={wrong ? m.entry_email_invalid() : undefined}>
        <Input
          type="email"
          inputMode="email"
          value={email}
          onChange={(event) => {
            setEmail(event.target.value);
            setWrong(false);
            setKey(crypto.randomUUID());
            send.reset();
          }}
        />
      </Field>
    </GuardianDialog>
  );
}

/** Confirms the end of an invitation or an access. */
export function StopDialog(props: {
  title: string;
  note: string;
  action: string;
  stop: () => Promise<void>;
  close: (done: boolean) => void;
}) {
  const { title, note, action, stop, close } = props;
  const save = useMutation({ gcTime: 0, mutationFn: () => stop(), onSuccess: () => close(true) });
  return (
    <GuardianDialog
      danger
      title={title}
      note={note}
      action={action}
      busy={save.isPending}
      error={save.error}
      close={() => close(false)}
      submit={() => save.mutate()}
    >
      {null}
    </GuardianDialog>
  );
}
