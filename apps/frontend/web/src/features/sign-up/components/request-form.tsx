import type { PublishedPlan, Signup } from "@cendekia/api-client/billing";
import { nsmPattern } from "@cendekia/core/organization";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import {
  AddressBookIcon,
  GraduationCapIcon,
  ListChecksIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

import { FormError, problemCode } from "~/api/errors";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { signUpApi } from "../hooks/sign-up-api";
import {
  type Draft,
  type DraftUnit,
  hasNsm,
  levelOptions,
  maxUnits,
  newUnit,
  requestOf,
} from "../model/draft";
import { needs } from "../model/needs";
import { EstimateCard } from "./estimate-card";
import { StudentsInput } from "./students-input";

const typed = (form: FormData, name: string) => {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
};

/** The request itself: the schools, what they need and who to call (spec 0052 FR-003). */
export function RequestForm({
  plan,
  draft,
  request,
  onChange,
  onBack,
  onSent,
  onStale,
  onReview,
}: {
  plan: PublishedPlan;
  draft: Draft;
  /** The open request being changed. */
  request?: Signup | undefined;
  onChange: (draft: Draft) => void;
  onBack: () => void;
  onStale: () => void;
  onReview: (() => void) | undefined;
  onSent: (request: Signup) => void;
}) {
  const { errors, check, clear } = useFormCheck();
  const [unpicked, setUnpicked] = useState(false);
  const command = useCommand<FormData, Signup>({
    send: async (_, form) => {
      if (!draft.needs.length) throw new FormError(m.signup_needs_pick());
      const contact = {
        name: typed(form, "contactName"),
        role: typed(form, "contactRole"),
        phone: typed(form, "phone"),
      };
      return signUpApi
        .send(requestOf({ ...draft, plan: plan.code }, contact, request))
        .catch((error: unknown) => {
          if (problemCode(error) !== "signup-decided") throw error;
          onStale();
          throw new FormError(m.signup_stale());
        });
    },
    done: (sent) => {
      if (request) toast.success(m.signup_saved());
      onSent(sent);
    },
  });
  const change = (next: Draft) => {
    clear();
    command.changed();
    onChange(next);
  };
  return (
    <form
      noValidate
      autoComplete="on"
      className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_22rem] lg:gap-6"
      onSubmit={(event) => {
        event.preventDefault();
        setUnpicked(!draft.needs.length);
        if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
      }}
    >
      <fieldset disabled={command.busy} className="grid min-w-0 gap-4 lg:gap-6">
        <SchoolsCard draft={draft} errors={errors} onChange={change} />
        <Card>
          <CardHeader icon={<ListChecksIcon />} title={m.signup_needs()} />
          <CardBody className="gap-3">
            <Needs
              picked={draft.needs}
              onChange={(picked) => {
                setUnpicked(false);
                change({ ...draft, needs: picked });
              }}
            />
            {unpicked && (
              <p role="alert" className="text-sm text-destructive-ink">
                {m.signup_needs_pick()}
              </p>
            )}
            <Field label={m.signup_note()} optional>
              <Textarea
                name="note"
                rows={3}
                maxLength={500}
                value={draft.note}
                onChange={(event) => change({ ...draft, note: event.target.value })}
              />
            </Field>
          </CardBody>
        </Card>
        <ContactCard contact={request?.contact} errors={errors} onChange={command.changed} />
      </fieldset>
      <EstimateCard plan={plan} units={draft.units}>
        <Button type="submit" variant="primary" className="w-full" loading={command.busy}>
          {request ? m.signup_save() : m.signup_send()}
        </Button>
        <Button type="button" variant="ghost" className="w-full" onClick={onBack}>
          {m.signup_back()}
        </Button>
        <Failure text={command.failure} />
        {onReview && (
          <Button type="button" variant="ghost" onClick={onReview}>
            {m.signup_review_new()}
          </Button>
        )}
      </EstimateCard>
    </form>
  );
}

function SchoolsCard({
  draft,
  errors,
  onChange,
}: {
  draft: Draft;
  errors: Readonly<Record<string, string>>;
  onChange: (draft: Draft) => void;
}) {
  const changeUnit = (next: DraftUnit) =>
    onChange({
      ...draft,
      units: draft.units.map((unit) => (unit.key === next.key ? next : unit)),
    });
  return (
    <Card>
      <CardHeader icon={<GraduationCapIcon />} title={m.signup_schools()} />
      <CardBody className="gap-5">
        <Field
          label={m.signup_foundation()}
          hint={m.signup_foundation_hint()}
          error={errors.foundation}
        >
          <Input
            name="foundation"
            required
            maxLength={200}
            autoComplete="organization"
            value={draft.foundation}
            onChange={(event) => onChange({ ...draft, foundation: event.target.value })}
          />
        </Field>
        {draft.units.map((unit, index) => (
          <UnitFields
            key={unit.key}
            unit={unit}
            n={index + 1}
            errors={errors}
            onChange={changeUnit}
            onRemove={
              draft.units.length > 1
                ? () =>
                    onChange({
                      ...draft,
                      units: draft.units.filter(({ key }) => key !== unit.key),
                    })
                : undefined
            }
          />
        ))}
        {draft.units.length < maxUnits && (
          <Button
            type="button"
            className="self-start"
            onClick={() => onChange({ ...draft, units: [...draft.units, newUnit()] })}
          >
            <PlusIcon aria-hidden />
            {m.signup_school_add()}
          </Button>
        )}
      </CardBody>
    </Card>
  );
}

function ContactCard({
  contact,
  errors,
  onChange,
}: {
  contact: Signup["contact"];
  errors: Readonly<Record<string, string>>;
  onChange: () => void;
}) {
  return (
    <Card>
      <CardHeader icon={<AddressBookIcon />} title={m.signup_contact()} />
      <CardBody className="gap-5">
        <div className="grid items-start gap-5 sm:grid-cols-2">
          <Field label={m.signup_contact_name()} error={errors.contactName}>
            <Input
              name="contactName"
              required
              maxLength={150}
              autoComplete="name"
              defaultValue={contact?.name}
              onChange={onChange}
            />
          </Field>
          <Field label={m.signup_contact_role()} error={errors.contactRole}>
            <Input
              name="contactRole"
              required
              maxLength={100}
              autoComplete="organization-title"
              placeholder={m.signup_contact_role_example()}
              defaultValue={contact?.role}
              onChange={onChange}
            />
          </Field>
          <Field label={m.signup_phone()} hint={m.signup_phone_wrong()} error={errors.phone}>
            <Input
              name="phone"
              type="tel"
              required
              autoComplete="tel"
              pattern="(\+?62|0)[\s.\-]*[1-9][0-9\s.\-]{7,18}"
              title={m.signup_phone_wrong()}
              defaultValue={contact?.phone}
              onChange={onChange}
            />
          </Field>
        </div>
        <p className="text-sm text-pretty text-muted-foreground">{m.signup_privacy()}</p>
      </CardBody>
    </Card>
  );
}

function UnitFields({
  unit,
  n,
  errors,
  onChange,
  onRemove,
}: {
  unit: DraftUnit;
  n: number;
  errors: Readonly<Record<string, string>>;
  onChange: (unit: DraftUnit) => void;
  onRemove: (() => void) | undefined;
}) {
  const nsm = hasNsm(unit.level);
  return (
    <fieldset className="grid gap-4 rounded-lg bg-subtle p-4">
      <legend className="contents">
        <span className="flex min-h-8 items-center justify-between gap-3">
          <span className="text-sm font-semibold">{m.signup_school({ n })}</span>
          {onRemove && (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label={m.signup_school_remove({ n })}
              onClick={onRemove}
            >
              <TrashIcon aria-hidden />
            </Button>
          )}
        </span>
      </legend>
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <Field
          label={m.signup_school_name()}
          error={errors[`name-${unit.key}`]}
          className="sm:col-span-2"
        >
          <Input
            name={`name-${unit.key}`}
            required
            maxLength={200}
            value={unit.name}
            onChange={(event) => onChange({ ...unit, name: event.target.value })}
          />
        </Field>
        <Field label={m.signup_level()}>
          <Select
            value={unit.level}
            onValueChange={(level) => onChange({ ...unit, level: level as DraftUnit["level"] })}
            options={levelOptions}
          />
        </Field>
        <Field label={m.signup_students()} error={errors[`students-${unit.key}`]}>
          <StudentsInput unit={unit} onChange={onChange} />
        </Field>
        <Field label="NPSN" error={errors[`npsn-${unit.key}`]} optional={nsm}>
          <Input
            name={`npsn-${unit.key}`}
            required={!(nsm && unit.nsm)}
            maxLength={8}
            pattern="[0-9A-Za-z]{8}"
            title={m.signup_npsn_wrong()}
            className="uppercase tabular"
            value={unit.npsn}
            onChange={(event) => onChange({ ...unit, npsn: event.target.value })}
          />
        </Field>
        {nsm && (
          <Field label="NSM" error={errors[`nsm-${unit.key}`]} optional>
            <Input
              name={`nsm-${unit.key}`}
              inputMode="numeric"
              maxLength={12}
              pattern={nsmPattern}
              title={m.signup_nsm_wrong()}
              className="tabular"
              value={unit.nsm}
              onChange={(event) => onChange({ ...unit, nsm: event.target.value })}
            />
          </Field>
        )}
      </div>
    </fieldset>
  );
}

function Needs({
  picked,
  onChange,
}: {
  picked: Draft["needs"];
  onChange: (picked: Draft["needs"]) => void;
}) {
  return (
    <fieldset className="grid gap-1.5 sm:grid-cols-2">
      <legend className="sr-only">{m.signup_needs()}</legend>
      {(Object.entries(needs) as [Draft["needs"][number], () => string][]).map(([key, label]) => (
        <label
          key={key}
          className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-3 text-sm shadow-control transition-shadow hover:bg-subtle has-data-[state=checked]:bg-primary-soft has-data-[state=checked]:shadow-selected"
        >
          <Checkbox
            checked={picked.includes(key)}
            onCheckedChange={(on) =>
              onChange(on === true ? [...picked, key] : picked.filter((other) => other !== key))
            }
          />
          {label()}
        </label>
      ))}
    </fieldset>
  );
}
