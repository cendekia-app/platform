import type { GuardianAccess } from "@cendekia/api-client/auth";
import type { Guardian } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { DeviceMobileIcon, EnvelopeSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";

import { cancelInvitation, endAccess, invite, portalAccess } from "../hooks/portal-access-api";
import type { GuardianAccess as Can } from "../model/guardian";
import { accessStep, childSights, sightLabel } from "../model/portal-access";
import { AccessState, InviteDialog, StopDialog } from "./access-dialogs";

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
            <AccessState access={data} />
            <Checklist person={person} access={data} canRecord={can.recordConsent} />
          </>
        ) : access.isError ? (
          <ErrorState onRetry={() => void access.refetch()} />
        ) : (
          <Skeleton className="h-28" />
        )}
      </CardBody>
      {data && acting === "invite" && (
        <InviteDialog
          title={m.portal_access_invite()}
          note={m.portal_access_invite_note({ name: person.fullName })}
          label={m.portal_access_email()}
          address={person.email}
          send={invite.bind(null, unit, person.id)}
          close={close}
        />
      )}
      {data?.invitation && acting === "cancel" && (
        <StopDialog
          title={m.entry_revoke_title({ name: person.fullName })}
          note={m.entry_revoke_effect({ name: person.fullName })}
          action={m.entry_revoke()}
          stop={cancelInvitation.bind(null, unit, data.invitation.id)}
          close={(done) => close(done ? m.entry_invite_cancelled() : undefined)}
        />
      )}
      {data?.link && acting === "end" && (
        <StopDialog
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
