import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";
import { PIN_LENGTH, PinInput } from "@cendekia/ui/components/pin-input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { ArrowRightIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { AppVersion } from "~/components/app-version";
import { portalHome } from "~/lib/portal-paths";

import { acceptInvitation, inspectInvitation } from "../hooks/portal-api";
import { invitationRefusal } from "../model/invitation-refusal";

type Props = {
  token: string | undefined;
  /** What to do before the PIN when nobody is signed in yet. */
  signIn?: ReactNode;
  exit?: ReactNode;
};

/** The guardian's invitation: whose school it is, then the PIN only the guardian knows. */
export function AcceptInvitation({ token, signIn, exit }: Props) {
  const invitation = useQuery({
    queryKey: ["family-portal", "invitation"],
    queryFn: () => inspectInvitation(token ?? ""),
    enabled: !!token,
    gcTime: 0,
    retry: false,
  });
  const [over, setOver] = useState(false);
  const data = invitation.data;
  const refusal = invitationRefusal(invitation.error);
  const invalid = over || !token || (data && data.status !== "pending") || refusal?.kind === "over";
  return (
    <EntryFrame
      title={invalid ? m.entry_invitation() : m.guardian_invite_title()}
      description={
        !invalid && data
          ? m.guardian_invite_from({ school: data.unitName, email: data.maskedEmail })
          : undefined
      }
      footer={<AppVersion />}
    >
      {invalid ? (
        <p role="alert" className="text-sm">
          {m.guardian_invite_invalid()}
        </p>
      ) : data ? (
        (signIn ?? <PinForm token={token} email={data.maskedEmail} onOver={() => setOver(true)} />)
      ) : invitation.isError ? (
        <>
          <p role="alert" className="text-sm">
            {refusal?.kind === "told" ? refusal.text : m.guardian_invite_later()}
          </p>
          <Button onClick={() => void invitation.refetch()}>{m.list_retry()}</Button>
        </>
      ) : (
        <Skeleton className="h-32" />
      )}
      {exit}
    </EntryFrame>
  );
}

function refusalText(refusal: ReturnType<typeof invitationRefusal>, email: string) {
  if (refusal?.kind === "told") return refusal.text;
  if (refusal?.kind === "other-email") return m.guardian_invite_other_email({ email });
  return undefined;
}

function PinForm({ token, email, onOver }: { token: string; email: string; onOver: () => void }) {
  const [pin, setPin] = useState("");
  const [short, setShort] = useState(false);
  const accept = useMutation({
    gcTime: 0,
    retry: false,
    // A refusal is an answer this form shows, so only a real failure reaches the app's error toast.
    mutationFn: () =>
      acceptInvitation(token, pin).then(
        () => undefined,
        (error: unknown) => {
          const refusal = invitationRefusal(error);
          if (!refusal) throw error;
          return refusal;
        },
      ),
    onSuccess: (refusal) => {
      // A full load, so nothing from before the sign-in stays in memory.
      if (!refusal) window.location.replace(portalHome);
      else if (refusal.kind === "over") onOver();
    },
    onSettled: () => setPin(""),
  });
  const problem = short ? m.guardian_invite_short() : refusalText(accept.data, email);
  return (
    <form
      noValidate
      autoComplete="off"
      className="grid gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        const missing = pin.length < PIN_LENGTH;
        setShort(missing);
        if (missing) event.currentTarget.querySelector("input")?.focus();
        else if (!accept.isPending) accept.mutate();
      }}
    >
      <div className="grid gap-1">
        <span aria-hidden className="text-sm font-medium">
          {m.guardian_invite_pin()}
        </span>
        <PinInput
          label={m.guardian_invite_pin()}
          pin={pin}
          invalid={!!problem}
          hint={m.guardian_invite_forgot()}
          onChange={(digits) => {
            setPin(digits);
            setShort(false);
            if (accept.data) accept.reset();
          }}
        />
        {problem && (
          <p role="alert" className="text-center text-sm text-destructive-ink">
            {problem}
          </p>
        )}
      </div>
      <Button type="submit" variant="primary" loading={accept.isPending}>
        <ArrowRightIcon aria-hidden />
        {m.guardian_invite_open()}
      </Button>
    </form>
  );
}
