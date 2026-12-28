import type { StudentAccess } from "@cendekia/api-client/auth";
import type { Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { EnvelopeSimpleIcon, StudentIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";

import { cancelInvitation, endAccess, invite, studentAccess } from "../hooks/student-account-api";
import { studentObstacle, studentStep } from "../model/portal-access";
import type { StudentAccountAccess as Can } from "../model/student-form";
import { AccessState, InviteDialog, StopDialog } from "./access-dialogs";

type Action = "invite" | "cancel" | "end";
type Props = { unit: string; student: Student; can: Can };

/** The student's own sign-in: what is still missing, the invitation, and the access itself (0038 UX-001). */
export function StudentAccountCard({ unit, student, can }: Props) {
  const [acting, act] = useState<Action>();
  const access = useQuery({
    queryKey: ["student-account", unit, student.id],
    queryFn: () => studentAccess(unit, student.id),
    gcTime: 0,
  });
  const data = access.data;
  const name = student.fullName;
  function close(done?: string) {
    act(undefined);
    if (done) toast.success(done);
    void access.refetch();
  }
  return (
    <Card>
      <CardHeader
        icon={<StudentIcon />}
        title={m.student_account()}
        actions={data && <StepActions access={data} can={can} act={act} />}
      />
      <CardBody>
        {data ? (
          <Standing access={data} canRecord={can.recordConsent} />
        ) : access.isError ? (
          <ErrorState onRetry={() => void access.refetch()} />
        ) : (
          <Skeleton className="h-16" />
        )}
      </CardBody>
      {acting === "invite" && (
        <InviteDialog
          title={m.student_account_invite()}
          note={m.student_account_invite_note({ name })}
          label={m.student_account_email()}
          hint={m.student_account_email_hint()}
          send={invite.bind(null, unit, student.id)}
          close={close}
        />
      )}
      {data?.invitation && acting === "cancel" && (
        <StopDialog
          title={m.entry_revoke_title({ name })}
          note={m.entry_revoke_effect({ name })}
          action={m.entry_revoke()}
          stop={cancelInvitation.bind(null, unit, data.invitation.id)}
          close={(done) => close(done ? m.entry_invite_cancelled() : undefined)}
        />
      )}
      {data?.link && acting === "end" && (
        <StopDialog
          title={m.portal_access_end()}
          note={m.student_account_end_note({ name })}
          action={m.portal_access_end()}
          stop={endAccess.bind(null, unit, data.link.id)}
          close={(done) => close(done ? m.portal_access_ended() : undefined)}
        />
      )}
    </Card>
  );
}

function StepActions(props: { access: StudentAccess; can: Can; act: (action: Action) => void }) {
  const { access, can, act } = props;
  const step = studentStep(access);
  if (step === "linked")
    return can.end && <Button onClick={() => act("end")}>{m.portal_access_end()}</Button>;
  if (!can.invite || step === "blocked") return null;
  return (
    <>
      {step === "invited" && (
        <Button variant="ghost" onClick={() => act("cancel")}>
          {m.entry_revoke()}
        </Button>
      )}
      {access.standing === "ready" && (
        <Button onClick={() => act("invite")}>
          <EnvelopeSimpleIcon aria-hidden />
          {step === "invited" ? m.portal_access_invite_again() : m.student_account_invite()}
        </Button>
      )}
    </>
  );
}

function Standing({ access, canRecord }: { access: StudentAccess; canRecord: boolean }) {
  const obstacle = studentObstacle[access.standing];
  if (!obstacle)
    return (
      <>
        <AccessState access={access} />
        <p className="text-sm text-muted-foreground">{m.student_account_shows()}</p>
      </>
    );
  return (
    <>
      <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
        <Badge tone="warning">{m.student_account_paused()}</Badge>
        {obstacle()}
      </p>
      {canRecord && access.standing === "consent_missing" && (
        <Button asChild variant="secondary" className="mt-3 self-start">
          <Link to="/integration/privacy" search={true}>
            {m.portal_access_record()}
          </Link>
        </Button>
      )}
    </>
  );
}
