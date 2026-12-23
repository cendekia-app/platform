import { ApiError } from "@cendekia/api-client";
import {
  createGuardianBodyEmailMax,
  createGuardianBodyFullNameMax,
  createGuardianBodyNikMax,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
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
import { ArrowsClockwiseIcon, CheckIcon, XCircleIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import {
  guardianProblem,
  relationshipLabel,
  type Contact,
  type ContactProblems,
  type Relation,
  type Relationship,
} from "../model/guardian";
import { control } from "./student-status-dialog";

/** "stale" asks the caller to load the record again, because somebody else changed it first. */
export type Outcome = "saved" | "stale" | undefined;

type DialogProps = {
  title: string;
  note?: ReactNode;
  action: string;
  danger?: boolean;
  disabled?: boolean;
  busy: boolean;
  error?: unknown;
  submit: () => void;
  close: (outcome: Outcome) => void;
  children: ReactNode;
};

/** The one form dialog of the guardian screens: a note, the fields, the refusal and two actions. */
export function GuardianDialog(props: DialogProps) {
  const { title, note, action, danger, disabled, busy, error, submit, close, children } = props;
  const stale = error instanceof ApiError && error.status === 412;
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !busy) close(undefined);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          {note && <p className="mb-4 text-sm text-muted-foreground">{note}</p>}
          <form
            id="guardian-form"
            method="post"
            autoComplete="off"
            onSubmit={(e) => {
              e.preventDefault();
              if (!busy && !disabled) submit();
            }}
          >
            <fieldset
              disabled={busy}
              className="grid min-w-0 gap-3 pointer-coarse:[&_:is(button,input,select)]:min-h-11"
            >
              {children}
            </fieldset>
          </form>
          {!!error && (
            <p role="alert" className="mt-3 text-sm text-destructive-ink">
              {guardianProblem(error)}
            </p>
          )}
        </DialogBody>
        <DialogFooter className="max-sm:[&_button]:w-full [&_button]:pointer-coarse:min-h-11">
          <Button variant="secondary" disabled={busy} onClick={() => close(undefined)}>
            {m.period_cancel()}
          </Button>
          {stale ? (
            <Button variant="primary" onClick={() => close("stale")}>
              <ArrowsClockwiseIcon aria-hidden />
              {m.pupil_reload()}
            </Button>
          ) : (
            <Button
              variant={danger ? "danger" : "primary"}
              form="guardian-form"
              type="submit"
              disabled={busy || disabled}
            >
              {danger ? <XCircleIcon aria-hidden /> : <CheckIcon aria-hidden />}
              {action}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

export function ContactFields({
  value,
  problems,
  editing,
  change,
}: {
  value: Contact;
  problems: ContactProblems;
  editing?: boolean;
  change: (value: Contact) => void;
}) {
  const props = (key: keyof Contact) => ({
    name: key,
    value: value[key],
    onChange: (e: { target: { value: string } }) => change({ ...value, [key]: e.target.value }),
  });
  return (
    <>
      <Field label={m.staff_name()} error={problems.fullName}>
        <Input {...props("fullName")} required maxLength={createGuardianBodyFullNameMax} />
      </Field>
      <Field
        label={m.staff_nik()}
        optional
        hint={editing ? m.pupil_replace() : undefined}
        error={problems.nik}
      >
        <Input {...props("nik")} inputMode="numeric" maxLength={createGuardianBodyNikMax} />
      </Field>
      <Field label={m.family_phone()} optional error={problems.phone}>
        <Input {...props("phone")} type="tel" maxLength={24} />
      </Field>
      <Field label={m.staff_email()} optional error={problems.email}>
        <Input {...props("email")} type="email" maxLength={createGuardianBodyEmailMax} />
      </Field>
    </>
  );
}

export type RelationDraft = { relationship: Relationship | ""; isPrimary: boolean };
export const complete = (draft: RelationDraft): draft is Relation => draft.relationship !== "";

export function RelationFields({
  value,
  replaces,
  change,
}: {
  value: RelationDraft;
  /** Said while "wali utama" is ticked: whom this guardian replaces. */
  replaces?: string;
  change: (value: RelationDraft) => void;
}) {
  return (
    <>
      <Field label={m.family_relationship()} htmlFor="relationship">
        <select
          id="relationship"
          className={control}
          required
          value={value.relationship}
          onChange={(e) =>
            change({ ...value, relationship: e.target.value as RelationDraft["relationship"] })
          }
        >
          <option value="">{m.pupil_blank()}</option>
          {Object.entries(relationshipLabel).map(([key, label]) => (
            <option key={key} value={key}>
              {label()}
            </option>
          ))}
        </select>
      </Field>
      <div>
        <label className="flex min-h-10 items-center gap-2">
          <Checkbox
            checked={value.isPrimary}
            onCheckedChange={(checked) => change({ ...value, isPrimary: checked === true })}
          />
          {m.family_make_primary()}
        </label>
        <output className="block text-sm text-muted-foreground">
          {value.isPrimary && replaces}
        </output>
      </div>
    </>
  );
}
