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
  // A withdrawal answers the consent it ends, so it keeps that consent's notice and authority.
  const noticeId = withdraw ? decision?.noticeId : notice.data?.id;
  const authorityId = withdraw ? decision?.authorityId : guardian.authorityId;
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
  const monthAgo = formatIsoDate(new Date(today.getTime() - oldestDays * 86_400_000));
  const first =
    withdraw && decision && decision.decidedOn > monthAgo ? decision.decidedOn : monthAgo;

  return (
    <Dialog open onOpenChange={(visible) => !visible && !save.isPending && onClose(false)}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{purpose.title}</DialogTitle>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-6">
          <p className="text-sm wrap-anywhere text-muted-foreground">{purpose.description}</p>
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
              ...(notice.data
                ? [
                    {
                      label: m.privacy_notice(),
                      value: m.privacy_notice_short({ version: notice.data.version }),
                    },
                  ]
                : []),
            ]}
          />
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
                {!withdraw && (
                  <Field label={m.privacy_answer()} error={errors.decision}>
                    <ChoiceGroup name="decision" required onValueChange={changed}>
                      <ChoiceItem value="given">{m.privacy_consent_give()}</ChoiceItem>
                      <ChoiceItem value="refused">{m.privacy_consent_refuse()}</ChoiceItem>
                    </ChoiceGroup>
                  </Field>
                )}
                <Field label={m.privacy_date()} error={errors.day}>
                  <DatePicker
                    name="day"
                    required
                    defaultValue={formatIsoDate(today)}
                    min={first}
                    max={formatIsoDate(today)}
                  />
                </Field>
                <Field label={m.privacy_evidence()}>
                  <ChoiceGroup
                    value={evidence}
                    onValueChange={(value) => {
                      setEvidence(value as Evidence);
                      changed();
                    }}
                  >
                    <ChoiceItem value="signed_form">{evidences.signed_form()}</ChoiceItem>
                    <ChoiceItem value="witnessed_in_person">
                      {evidences.witnessed_in_person()}
                    </ChoiceItem>
                  </ChoiceGroup>
                </Field>
                {evidence === "signed_form" && (
                  <Field
                    label={m.privacy_photo()}
                    error={needsPhoto ? m.privacy_photo_needed() : undefined}
                  >
                    <FileDrop
                      multiple={false}
                      files={photos}
                      onFiles={(files) => {
                        setPhotos(files);
                        changed();
                      }}
                      accept="image/jpeg,image/png"
                      hint={m.privacy_photo_hint()}
                      maxBytes={largestPhoto}
                      disabled={save.isPending}
                    />
                  </Field>
                )}
              </fieldset>
            </form>
          )}
          {save.error && (
            <p role="alert" className="text-sm text-destructive-ink">
              {save.error instanceof FormError ? save.error.message : errorMessage(save.error)}
            </p>
          )}
        </DialogBody>
        {open && (
          <DialogFooter>
            <Button variant="ghost" disabled={save.isPending} onClick={() => onClose(false)}>
              {m.period_cancel()}
            </Button>
            <Button
              className="sm:ml-auto"
              type="submit"
              form="privacy-consent"
              variant={withdraw ? "danger" : "primary"}
              loading={save.isPending}
            >
              {withdraw ? m.privacy_save_withdrawal() : m.privacy_save_answer()}
            </Button>
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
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
