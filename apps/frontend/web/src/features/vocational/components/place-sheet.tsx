import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import type { FormErrors } from "~/components/forms/form-sheet";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { periodText, workModes } from "~/lib/vocational";

import { keys, vocationalApi } from "../hooks/vocational-api";
import { lengthHint, lengthText } from "../model/length";
import { namesOf, pickedFrom } from "../model/picked";
import { openPartners } from "../model/standing";
import { PupilsField, sendPupils } from "./pupils-field";
import { TermsFields, termsOf } from "./terms-fields";

/** Places pupils at one partner: all of them, or none (0066 FR-003). */
export function PlaceSheet({
  unit,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState(() => pickedFrom());
  const [starts, setStarts] = useState("");
  const [ends, setEnds] = useState("");
  const partners = useQuery({
    queryKey: keys.partners(unit),
    queryFn: () => vocationalApi.partners(unit),
  });
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => vocationalApi.staff(unit) });
  const open = openPartners(partners.data?.items ?? [], today);
  const steps: FormStep[] = [
    {
      key: "partner",
      label: m.voc_step_partner(),
      loading: partners.isPending,
      missing: () => (open.length === 0 ? m.voc_partner_first() : undefined),
      fields: (errors, changed) => (
        <>
          <PartnerField {...{ partners, open, errors, changed }} />
          <div className="grid items-start gap-5 sm:grid-cols-2">
            <Field label={m.voc_starts()} error={errors.starts}>
              <DatePicker
                name="starts"
                required
                today={today}
                onChange={(day) => {
                  setStarts(day);
                  changed();
                }}
              />
            </Field>
            <Field label={m.voc_ends()} hint={lengthHint({ starts, ends })} error={errors.ends}>
              <DatePicker
                name="ends"
                required
                today={today}
                min={starts || undefined}
                onChange={(day) => {
                  setEnds(day);
                  changed();
                }}
              />
            </Field>
          </div>
        </>
      ),
    },
    {
      key: "terms",
      label: m.voc_step_guides(),
      fields: (errors, changed) => <TermsFields unit={unit} errors={errors} onChange={changed} />,
    },
    {
      key: "pupils",
      label: m.lvo_pupil(),
      missing: () => (picked.ids.length === 0 ? m.aff_choose_some() : undefined),
      fields: (_, changed) => (
        <PupilsField
          {...{ unit, today, picked }}
          onPick={(next) => {
            pick(next);
            changed();
          }}
        />
      ),
    },
  ];
  return (
    <StepDialog
      title={m.voc_place()}
      submit={m.voc_place()}
      steps={steps}
      review={(form) => {
        const { supervisorId, mentor, mode } = termsOf(form);
        return [
          {
            label: m.voc_partner(),
            value: open.find(({ id }) => id === formText(form, "partnerId"))?.name,
          },
          {
            label: m.voc_period(),
            value: `${periodText({ starts, ends })} (${lengthText({ starts, ends })})`,
          },
          {
            label: m.voc_supervisor(),
            value: staff.data?.find(({ id }) => id === supervisorId)?.fullName,
          },
          { label: m.pkl_mentor(), value: mentor },
          { label: m.pkl_mode(), value: workModes[mode]() },
          { label: m.lvo_pupil(), value: namesOf(picked) },
        ];
      }}
      send={(_, form) =>
        sendPupils(picked, (studentIds) =>
          vocationalApi.place(unit, {
            ...termsOf(form),
            partnerId: formText(form, "partnerId"),
            starts,
            ends,
            studentIds,
          }),
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}

function PartnerField({
  partners,
  open,
  errors,
  changed,
}: {
  partners: UseQueryResult<Awaited<ReturnType<typeof vocationalApi.partners>>>;
  open: ReturnType<typeof openPartners>;
  errors: FormErrors;
  changed: () => void;
}) {
  return (
    <ListState
      query={partners}
      explain={errorMessage}
      empty={
        partners.data && open.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.voc_partner_first()}</p>
        ) : undefined
      }
    >
      {() => (
        <Field label={m.voc_partner()} error={errors.partnerId}>
          <SearchSelect
            name="partnerId"
            required
            placeholder={m.voc_partner_pick()}
            onValueChange={changed}
            options={open.map(({ id, name, agreementUntil }) => ({
              value: id,
              label: name,
              hint:
                agreementUntil &&
                m.voc_agreement_until_short({ day: shortPlainDay(agreementUntil) }),
            }))}
          />
        </Field>
      )}
    </ListState>
  );
}
