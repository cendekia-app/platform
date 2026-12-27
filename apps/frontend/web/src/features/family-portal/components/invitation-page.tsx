import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DateInput } from "@cendekia/ui/components/date-input";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";
import { Field } from "@cendekia/ui/components/field";
import { PIN_LENGTH, PinInput } from "@cendekia/ui/components/pin-input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { isDate } from "@cendekia/ui/lib/calendar";
import { ArrowRightIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { AppVersion } from "~/components/app-version";
import { portalHome } from "~/lib/portal-paths";

import { acceptInvitation, inspectInvitation, type Invited } from "../hooks/portal-api";
import { invitationRefusal } from "../model/invitation-refusal";

type Props = {
  who: Invited;
  token: string | undefined;
  /** What to do before the proof when nobody is signed in yet. */
  signIn?: ReactNode;
  exit?: ReactNode;
};

const titles = { guardian: m.guardian_invite_title, student: m.student_invite_title };

/** An invitation to the portal: whose school it is, then what only the invited person knows. */
export function InvitationPage({ who, token, signIn, exit }: Props) {
  const invitation = useQuery({
    queryKey: ["family-portal", "invitation", who],
    queryFn: () => inspectInvitation(who, token ?? ""),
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
      title={invalid ? m.entry_invitation() : titles[who]()}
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
        (signIn ?? (
          <ProofForm
            who={who}
            token={token}
            email={data.maskedEmail}
            onOver={() => setOver(true)}
          />
        ))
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

type ProofFieldProps = {
  value: string;
  invalid: boolean;
  onChange: (value: string) => void;
};

const PinField = ({ value, ...field }: ProofFieldProps) => (
  <div className="grid gap-1">
    <span aria-hidden className="text-sm font-medium">
      {m.guardian_invite_pin()}
    </span>
    <PinInput
      label={m.guardian_invite_pin()}
      pin={value}
      hint={m.guardian_invite_forgot()}
      {...field}
    />
  </div>
);

const BirthField = ({ value, invalid, onChange }: ProofFieldProps) => (
  <Field label={m.student_invite_birth()} hint={m.student_invite_birth_hint()}>
    <DateInput value={value} aria-invalid={invalid} onChange={onChange} />
  </Field>
);

/** What each invited person proves themself with. */
const proofs = {
  guardian: {
    Field: PinField,
    complete: (pin: string) => pin.length === PIN_LENGTH,
    missing: m.guardian_invite_short,
    open: m.guardian_invite_open,
  },
  student: {
    Field: BirthField,
    complete: isDate,
    missing: m.student_invite_birth_wrong,
    open: m.student_invite_open,
  },
};

type ProofFormProps = { who: Invited; token: string; email: string; onOver: () => void };

function ProofForm({ who, token, email, onOver }: ProofFormProps) {
  const { Field: ProofField, complete, missing, open } = proofs[who];
  const [proof, setProof] = useState("");
  const [unfinished, setUnfinished] = useState(false);
  const accept = useMutation({
    gcTime: 0,
    retry: false,
    // A refusal is an answer this form shows, so only a real failure reaches the app's error toast.
    mutationFn: () =>
      acceptInvitation(who, token, proof).then(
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
    onSettled: () => setProof(""),
  });
  const problem = unfinished ? missing() : refusalText(accept.data, email);
  return (
    <form
      noValidate
      autoComplete="off"
      className="grid gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        const ready = complete(proof);
        setUnfinished(!ready);
        if (!ready) event.currentTarget.querySelector("input")?.focus();
        else if (!accept.isPending) accept.mutate();
      }}
    >
      <div className="grid gap-1">
        <ProofField
          value={proof}
          invalid={!!problem}
          onChange={(value) => {
            setProof(value);
            setUnfinished(false);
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
        {open()}
      </Button>
    </form>
  );
}
