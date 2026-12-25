import type { ConsentDecision } from "@cendekia/api-client/privacy";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import type { Found } from "~/components/directory/person-picker";
import { formPhoto } from "~/lib/form-photo";

import { noticeQuery } from "../hooks/notice-query";
import { recordConsent, uploadForm } from "../hooks/privacy-api";
import { evidences, nextStep, type Answer, type Guardian } from "../model/consent";
import { isMissing } from "../model/requests";
import { AnswerBadge } from "./answer-badge";

type Evidence = ConsentDecision["evidence"];
const oldestDays = 30;
const largestPhoto = 20 * 1024 * 1024;

/** A withdrawal answers the consent it ends, so it keeps that consent's notice and authority. */
const groundsOf = (ended: Answer["decision"]) => ({
  noticeId: ended?.noticeId,
  authorityId: ended?.authorityId,
});

/** The first day that can be entered: a month ago, and for a withdrawal never before the consent it ends. */
function earliest(today: Date, ended: Answer["decision"]) {
  const monthAgo = formatIsoDate(new Date(today.getTime() - oldestDays * 86_400_000));
  return ended && ended.decidedOn > monthAgo ? ended.decidedOn : monthAgo;
}

/** One guardian's answer to one purpose: what stands now and, for the office, the form to record the next one. */
export function ConsentSheet({
  unit,
  student,
  guardian,
  answer,
  canRecord,
  onClose,
}: {
  unit: string;
  student: Found;
  guardian: Guardian;
  answer: Answer;
  canRecord: boolean;
  onClose: (saved: boolean) => void;
}) {
  const { purpose, decision } = answer;
  const step = nextStep(guardian, answer);
  const withdraw = step === "withdraw";
  const notice = useQuery({ ...noticeQuery(unit), enabled: canRecord && step === "ask" });
  const { noticeId, authorityId } = withdraw
    ? groundsOf(decision)
    : { noticeId: notice.data?.id, authorityId: guardian.authorityId };
  const open = canRecord && (withdraw || step === "ask") && Boolean(noticeId && authorityId);

  const [today] = useState(() => new Date());
  const [evidence, setEvidence] = useState<Evidence>("signed_form");
  const [photos, setPhotos] = useState<File[]>([]);
  const [needsPhoto, setNeedsPhoto] = useState(false);
  const [key, setKey] = useState(() => crypto.randomUUID());
  // A second try sends the same answer with the same photo, not a new copy of it.
  const sent = useRef<{ photo: File; id: string }>(undefined);
  const { errors, check, clear } = useFormCheck();
  const save = useMutation({
    gcTime: 0,
    mutationFn: async (form: FormData) => {
      if (!noticeId || !authorityId) throw new FormError(m.form_invalid());
      const [photo] = photos;
      if (evidence === "signed_form" && photo && sent.current?.photo !== photo)
        sent.current = { photo, id: await uploadForm(unit, await formPhoto(photo)) };
      await recordConsent(unit, key, {
        studentId: student.id,
        guardianId: guardian.guardianId,
        purposeId: purpose.id,
        noticeId,
        authorityId,
        evidence,
        decision: withdraw ? "withdrawn" : (form.get("decision") as ConsentDecision["decision"]),
        decidedOn: form.get("day") as string,
        uploadId: evidence === "signed_form" ? sent.current?.id : undefined,
      });
    },
    onSuccess: () => {
      toast.success(withdraw ? m.privacy_withdrawn_saved() : m.privacy_consent_saved());
      onClose(true);
    },
  });
  const changed = () => {
    clear();
    setNeedsPhoto(false);
    save.reset();
    setKey(crypto.randomUUID());
  };

  return (
    <Dialog open onOpenChange={(visible) => !visible && !save.isPending && onClose(false)}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{purpose.title}</DialogTitle>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-6">
          <p className="text-sm wrap-anywhere text-muted-foreground">{purpose.description}</p>
          <Facts student={student} guardian={guardian} answer={answer} notice={notice.data} />
          {canRecord && <Blocked step={step} noticeError={notice.error} />}
          {open && (
            <form
              id="privacy-consent"
              noValidate
              autoComplete="off"
              onChange={changed}
              onSubmit={(event) => {
                event.preventDefault();
                const missing = evidence === "signed_form" && photos.length === 0;
                const valid = check(event.currentTarget);
                setNeedsPhoto(missing);
                if (valid && !missing && !save.isPending)
                  save.mutate(new FormData(event.currentTarget));
              }}
            >
              <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-5">
                <h3 className="font-semibold">
                  {withdraw ? m.privacy_record_withdrawal() : m.privacy_record_answer()}
                </h3>
                <AnswerFields
                  withdraw={withdraw}
                  errors={errors}
                  first={earliest(today, withdraw ? decision : undefined)}
                  today={formatIsoDate(today)}
                  evidence={evidence}
                  onEvidence={setEvidence}
                  photos={photos}
                  onPhotos={setPhotos}
                  photoError={needsPhoto ? m.privacy_photo_needed() : undefined}
                  disabled={save.isPending}
                  onChanged={changed}
                />
              </fieldset>
            </form>
          )}
          {save.error && <Refusal error={save.error} />}
        </DialogBody>
        {open && (
          <DialogFooter>
            <Buttons withdraw={withdraw} busy={save.isPending} onCancel={() => onClose(false)} />
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}

function Facts({
  student,
  guardian,
  answer,
  notice,
}: {
  student: Found;
  guardian: Guardian;
  answer: Answer;
  notice: { version: number } | undefined;
}) {
  const { decision } = answer;
  return (
    <FactGrid
      className="@lg:grid-cols-1"
      items={[
        { label: m.privacy_subject_student(), value: student.name },
        { label: m.privacy_subject_guardian(), value: guardian.name },
        {
          label: m.privacy_answer(),
          value: <AnswerBadge answer={answer} />,
        },
        ...(decision
          ? [
              {
                label: m.privacy_date(),
                value: formatDate(new Date(decision.decidedOn)),
              },
              { label: m.privacy_evidence(), value: evidences[decision.evidence]() },
            ]
          : []),
        ...(notice
          ? [
              {
                label: m.privacy_notice(),
                value: m.privacy_notice_short({ version: notice.version }),
              },
            ]
          : []),
      ]}
    />
  );
}

/** What the office fills in: the answer itself, its date and the proof of it. */
function AnswerFields({
  withdraw,
  errors,
  first,
  today,
  evidence,
  onEvidence,
  photos,
  onPhotos,
  photoError,
  disabled,
  onChanged,
}: {
  withdraw: boolean;
  errors: ReturnType<typeof useFormCheck>["errors"];
  first: string;
  today: string;
  evidence: Evidence;
  onEvidence: (evidence: Evidence) => void;
  photos: File[];
  onPhotos: (photos: File[]) => void;
  photoError: string | undefined;
  disabled: boolean;
  onChanged: () => void;
}) {
  return (
    <>
      {!withdraw && (
        <Field label={m.privacy_answer()} error={errors.decision}>
          <ChoiceGroup name="decision" required onValueChange={onChanged}>
            <ChoiceItem value="given">{m.privacy_consent_give()}</ChoiceItem>
            <ChoiceItem value="refused">{m.privacy_consent_refuse()}</ChoiceItem>
          </ChoiceGroup>
        </Field>
      )}
      <Field label={m.privacy_date()} error={errors.day}>
        <DatePicker name="day" required defaultValue={today} min={first} max={today} />
      </Field>
      <Field label={m.privacy_evidence()}>
        <ChoiceGroup
          value={evidence}
          onValueChange={(value) => {
            onEvidence(value as Evidence);
            onChanged();
          }}
        >
          <ChoiceItem value="signed_form">{evidences.signed_form()}</ChoiceItem>
          <ChoiceItem value="witnessed_in_person">{evidences.witnessed_in_person()}</ChoiceItem>
        </ChoiceGroup>
      </Field>
      {evidence === "signed_form" && (
        <Field label={m.privacy_photo()} error={photoError}>
          <FileDrop
            multiple={false}
            files={photos}
            onFiles={(files) => {
              onPhotos(files);
              onChanged();
            }}
            accept="image/jpeg,image/png"
            hint={m.privacy_photo_hint()}
            maxBytes={largestPhoto}
            disabled={disabled}
          />
        </Field>
      )}
    </>
  );
}

function Refusal({ error }: { error: Error }) {
  return (
    <p role="alert" className="text-sm text-destructive-ink">
      {error instanceof FormError ? error.message : errorMessage(error)}
    </p>
  );
}

function Buttons({
  withdraw,
  busy,
  onCancel,
}: {
  withdraw: boolean;
  busy: boolean;
  onCancel: () => void;
}) {
  return (
    <>
      <Button variant="ghost" disabled={busy} onClick={onCancel}>
        {m.period_cancel()}
      </Button>
      <Button
        className="sm:ml-auto"
        type="submit"
        form="privacy-consent"
        variant={withdraw ? "danger" : "primary"}
        loading={busy}
      >
        {withdraw ? m.privacy_save_withdrawal() : m.privacy_save_answer()}
      </Button>
    </>
  );
}

/** Why no answer can be recorded now, and what to do about it. */
function Blocked({
  step,
  noticeError,
}: {
  step: ReturnType<typeof nextStep>;
  noticeError: unknown;
}) {
  const reason =
    step === "unverified"
      ? m.privacy_unverified()
      : step === "closed"
        ? m.privacy_purpose_closed()
        : noticeError
          ? isMissing(noticeError)
            ? m.privacy_notice_first()
            : errorMessage(noticeError)
          : undefined;
  return (
    reason && (
      <output className="block rounded-lg bg-subtle px-3 py-2.5 text-sm text-muted-foreground">
        {reason}
      </output>
    )
  );
}
