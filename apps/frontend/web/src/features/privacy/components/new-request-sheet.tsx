import type { DataSubjectRequest } from "@cendekia/api-client/privacy";
import { createDataSubjectRequestBodyDescriptionMax } from "@cendekia/contracts/privacy";
import { formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import type { Found } from "~/components/directory/person-picker";

import { recordRequest } from "../hooks/privacy-api";
import {
  identityChecks,
  oldestReceipt,
  receivedAt,
  relations,
  relationsFor,
  requestTypes,
  subjectKinds,
  type Relation,
  type SubjectKind,
} from "../model/requests";
import { SubjectPicker } from "./subject-picker";

const options = <T extends string>(words: Record<T, () => string>) =>
  (Object.keys(words) as T[]).map((value) => ({ value, label: words[value]() }));

/** Records a request about personal data. The clock runs from when it came in, not from when it was typed. */
export function NewRequestSheet({
  unit,
  onClose,
}: {
  unit: string;
  onClose: (saved: boolean) => void;
}) {
  const [now] = useState(() => new Date());
  const [kind, setKind] = useState<SubjectKind>("student");
  const [person, setPerson] = useState<Found>();
  // One key per filled form, so a second try after a lost answer never records it twice.
  const [key, setKey] = useState(() => crypto.randomUUID());
  const { errors, check, clear } = useFormCheck();
  const save = useMutation({
    gcTime: 0,
    mutationFn: async (form: FormData) => {
      const text = (name: string) => form.get(name) as string;
      const at = receivedAt(text("day"), text("time"), Date.now());
      if (!at || !person) throw new FormError(m.privacy_bad_time());
      await recordRequest(unit, key, {
        subjectType: kind,
        subjectId: person.id,
        type: text("type") as DataSubjectRequest["type"],
        requesterRelation: text("relation") as Relation,
        identityCheck: text("identity") as DataSubjectRequest["identityCheck"],
        receivedAt: at,
        description: text("description").trim() || undefined,
      });
    },
    onSuccess: () => {
      toast.success(m.privacy_request_saved());
      onClose(true);
    },
  });
  const changed = () => {
    clear();
    save.reset();
    setKey(crypto.randomUUID());
  };
  return (
    <Dialog open onOpenChange={(visible) => !visible && !save.isPending && onClose(false)}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{m.privacy_new_request()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            id="privacy-request"
            autoComplete="off"
            noValidate
            onChange={changed}
            onSubmit={(event) => {
              event.preventDefault();
              if (check(event.currentTarget) && !save.isPending)
                save.mutate(new FormData(event.currentTarget));
            }}
          >
            <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-5">
              <div className="flex flex-col gap-1.5">
                <span className="text-sm font-medium">{m.privacy_whose()}</span>
                <Segmented<SubjectKind>
                  fill
                  label={m.privacy_whose()}
                  value={kind}
                  onChange={(to) => {
                    setKind(to);
                    setPerson(undefined);
                    changed();
                  }}
                  options={options(subjectKinds)}
                />
              </div>
              <SubjectPicker
                key={kind}
                unit={unit}
                kind={kind}
                label={m.privacy_name_of({ kind: subjectKinds[kind]().toLowerCase() })}
                picked={person}
                onPick={(found) => {
                  setPerson(found);
                  changed();
                }}
                error={errors.subject}
              />
              <Field label={m.privacy_request()} error={errors.type}>
                <Select
                  name="type"
                  required
                  placeholder={m.search_select_prompt()}
                  options={options(requestTypes)}
                />
              </Field>
              <Field label={m.privacy_requester()} error={errors.relation}>
                <Select
                  key={kind}
                  name="relation"
                  required
                  defaultValue={relationsFor[kind][0]}
                  options={relationsFor[kind].map((value) => ({
                    value,
                    label: relations[value](),
                  }))}
                />
              </Field>
              <Field label={m.privacy_identity()} error={errors.identity}>
                <Select
                  name="identity"
                  required
                  placeholder={m.search_select_prompt()}
                  options={options(identityChecks)}
                />
              </Field>
              <div className="grid gap-5 sm:grid-cols-[1fr_8rem] sm:gap-3">
                <Field label={m.privacy_received()} error={errors.day}>
                  <DatePicker
                    name="day"
                    required
                    defaultValue={formatIsoDate(now)}
                    min={formatIsoDate(oldestReceipt(now))}
                    max={formatIsoDate(now)}
                  />
                </Field>
                <Field label={m.privacy_time()} error={errors.time}>
                  <Input
                    name="time"
                    type="time"
                    required
                    defaultValue={formatTime(now).slice(0, 5).replace(".", ":")}
                  />
                </Field>
              </div>
              <Field
                label={m.privacy_description()}
                optional
                hint={m.privacy_description_hint()}
                error={errors.description}
              >
                <Textarea
                  name="description"
                  rows={4}
                  maxLength={createDataSubjectRequestBodyDescriptionMax}
                />
              </Field>
            </fieldset>
          </form>
          {save.error && (
            <p role="alert" className="mt-4 text-sm text-destructive-ink">
              {save.error instanceof FormError ? save.error.message : errorMessage(save.error)}
            </p>
          )}
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={() => onClose(false)}>
            {m.period_cancel()}
          </Button>
          <Button
            className="sm:ml-auto"
            variant="primary"
            type="submit"
            form="privacy-request"
            loading={save.isPending}
          >
            {m.privacy_save_request()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
