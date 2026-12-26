import type { GuardianAccess } from "@cendekia/api-client/auth";
import type { Guardian } from "@cendekia/api-client/people";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { DeviceMobileIcon, EnvelopeSimpleIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";

import { cancelInvitation, endAccess, invite, portalAccess } from "../hooks/portal-access-api";
import type { GuardianAccess as Can } from "../model/guardian";
import { accessStep, childSights, sightLabel } from "../model/portal-access";
import { GuardianDialog } from "./guardian-form";

type Action = "invite" | "cancel" | "end";
type Props = { unit: string; person: Guardian; can: Can };

/** The guardian's own way in to see their children: what is still missing, the invitation, and the access itself. */
export function PortalAccessCard({ unit, person, can }: Props) {
  const [acting, act] = useState<Action>();
  const access = useQuery({
    queryKey: ["guardian-portal-access", unit, person.id],
    queryFn: () => portalAccess(unit, person.id),
    gcTime: 0,
  });
  const data = access.data;
  function close(done?: string) {
    act(undefined);
    if (done) toast.success(done);
    void access.refetch();
  }
  return (
    <Card>
      <CardHeader
        icon={<DeviceMobileIcon />}
        title={m.portal_access()}
        actions={data && <StepActions access={data} can={can} act={act} />}
      />
      <CardBody>
        {data ? (
          <>
            <StepState access={data} />
            <Checklist person={person} access={data} canRecord={can.recordConsent} />
          </>
        ) : access.isError ? (
          <ErrorState onRetry={() => void access.refetch()} />
        ) : (
          <Skeleton className="h-28" />
        )}
      </CardBody>
      {data && acting === "invite" && <Invite unit={unit} person={person} close={close} />}
      {data?.invitation && acting === "cancel" && (
        <Stop
          title={m.entry_revoke_title({ name: person.fullName })}
          note={m.entry_revoke_effect({ name: person.fullName })}
          action={m.entry_revoke()}
          stop={cancelInvitation.bind(null, unit, data.invitation.id)}
          close={(done) => close(done ? m.entry_invite_cancelled() : undefined)}
        />
      )}
      {data?.link && acting === "end" && (
        <Stop
          title={m.portal_access_end()}
          note={m.portal_access_end_note({ name: person.fullName })}
          action={m.portal_access_end()}
          stop={endAccess.bind(null, unit, data.link.id)}
          close={(done) => close(done ? m.portal_access_ended() : undefined)}
        />
      )}
    </Card>
  );
}

function StepActions(props: { access: GuardianAccess; can: Can; act: (action: Action) => void }) {
  const { access, can, act } = props;
  const step = accessStep(access);
  if (step === "linked")
    return can.endPortal && <Button onClick={() => act("end")}>{m.portal_access_end()}</Button>;
  if (!can.invitePortal || step === "blocked") return null;
  return (
    <>
      {step === "invited" && (
        <Button variant="ghost" onClick={() => act("cancel")}>
          {m.entry_revoke()}
        </Button>
      )}
      <Button onClick={() => act("invite")}>
        <EnvelopeSimpleIcon aria-hidden />
        {step === "invited" ? m.portal_access_invite_again() : m.portal_access_invite()}
      </Button>
    </>
  );
}

function StepState({ access }: { access: GuardianAccess }) {
  const { link, invitation } = access;
  const step = accessStep(access);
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

/** What the server asks before a guardian may come in, with the way to what is missing. */
function Checklist(props: { person: Guardian; access: GuardianAccess; canRecord: boolean }) {
  const { person, access, canRecord } = props;
  const children = childSights(person.links, access);
  return (
    <>
      <ul className="divide-y">
        <li className="flex min-h-11 items-center justify-between gap-3 py-2 text-sm">
          {m.portal_access_pin()}
          <Badge tone={access.pinSet ? "success" : "warning"}>
            {access.pinSet ? m.portal_access_pin_ready() : m.portal_access_pin_missing()}
          </Badge>
        </li>
        {children.map((child) => (
          <li
            key={child.id}
            className="flex min-h-11 flex-wrap items-center justify-between gap-x-3 gap-y-1 py-2 text-sm"
          >
            <span className="min-w-0">{child.name}</span>
            <Badge tone={child.sight === "visible" ? "success" : "warning"}>
              {sightLabel[child.sight]()}
            </Badge>
          </li>
        ))}
      </ul>
      {canRecord && children.some((child) => child.sight === "unasked") && (
        <Button asChild variant="secondary" className="mt-3 self-start">
          <Link to="/integration/privacy" search={true}>
            {m.portal_access_record()}
          </Link>
        </Button>
      )}
    </>
  );
}

function Invite(props: { unit: string; person: Guardian; close: (done?: string) => void }) {
  const { unit, person, close } = props;
  const [email, setEmail] = useState(person.email ?? "");
  const [wrong, setWrong] = useState(false);
  const [key, setKey] = useState(() => crypto.randomUUID());
  const send = useMutation({
    gcTime: 0,
    mutationFn: () => invite(unit, person.id, email.trim(), key),
    onSuccess: () => close(m.entry_invited()),
  });
  return (
    <GuardianDialog
      title={m.portal_access_invite()}
      note={m.portal_access_invite_note({ name: person.fullName })}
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
      <Field label={m.portal_access_email()} error={wrong ? m.entry_email_invalid() : undefined}>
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

function Stop(props: {
  title: string;
  note: string;
  action: string;
  stop: () => Promise<void>;
  close: (done: boolean) => void;
}) {
  const { title, note, action, stop, close } = props;
  const save = useMutation({ gcTime: 0, mutationFn: stop, onSuccess: () => close(true) });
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
