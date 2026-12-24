import { ApiError } from "@cendekia/api-client";
import type {
  CreateGuardianRequest,
  FirstLink,
  Guardian,
  GuardianLink,
  GuardianSummary,
  ResetPINRequest,
  UpdateGuardianRequest,
} from "@cendekia/api-client/people";
import {
  createGuardianBodyNikRegExp,
  createGuardianBodyPhoneRegExp,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";

import { phoneNumber } from "~/lib/phone";

import { studentProblem } from "./student-status";

export type GuardianAccess = {
  list: boolean;
  read: boolean;
  edit: boolean;
  /** May search the foundation, register a guardian and link one to a student. */
  add: boolean;
  change: boolean;
  end: boolean;
  setPin: boolean;
  resetPin: boolean;
  /** Sees whether the guardian can sign in to the family portal; false while the unit has no portal. */
  portal: boolean;
  invitePortal: boolean;
  endPortal: boolean;
  recordConsent: boolean;
};
export type IdentityCheck = ResetPINRequest["identityCheck"];
export type Relationship = GuardianLink["relationship"];
export type Relation = Pick<FirstLink, "relationship" | "isPrimary">;
export type Identifier = { nik: string } | { phone: string };

export const relationshipLabel: Record<Relationship, () => string> = {
  mother: m.family_mother,
  father: m.family_father,
  guardian: m.family_guardian,
  other: m.family_other,
};
export const pinLabel: Record<GuardianSummary["pinStatus"], () => string> = {
  not_set: m.family_pin_not_set,
  active: m.family_pin_active,
  locked: m.family_pin_locked,
};
export const pinTone = { not_set: "neutral", active: "success", locked: "warning" } as const;

export function contact(data?: Guardian, known: Partial<Record<"nik" | "phone", string>> = {}) {
  return {
    fullName: data?.fullName ?? "",
    nik: known.nik ?? "",
    phone: data?.phone ?? known.phone ?? "",
    email: data?.email ?? "",
  };
}
export type Contact = ReturnType<typeof contact>;
export type ContactProblems = Partial<Record<keyof Contact, string>>;

export function identifierProblem(kind: "nik" | "phone", typed: string): string | undefined {
  if (kind === "nik")
    return createGuardianBodyNikRegExp.test(typed.trim()) ? undefined : m.pupil_bad_nik();
  return createGuardianBodyPhoneRegExp.test(phoneNumber(typed)) ? undefined : m.family_bad_phone();
}

export function checkContact(c: Contact): ContactProblems {
  const problems: ContactProblems = {};
  if (!c.fullName.trim()) problems.fullName = m.pupil_bad_name();
  const nik = c.nik && identifierProblem("nik", c.nik);
  if (nik) problems.nik = nik;
  const phone = c.phone && identifierProblem("phone", c.phone);
  if (phone) problems.phone = phone;
  if (c.email.trim() && !/^\S+@\S+\.\S+$/.test(c.email.trim()))
    problems.email = m.family_bad_email();
  return problems;
}

export function newGuardian(c: Contact, link: FirstLink, ack: boolean): CreateGuardianRequest {
  return {
    fullName: c.fullName.trim(),
    nik: c.nik.trim() || undefined,
    phone: c.phone ? phoneNumber(c.phone) : undefined,
    email: c.email.trim() || undefined,
    link,
    acknowledgePossibleDuplicate: ack || undefined,
  };
}

/** Only what changed. An emptied phone or email is cleared; an empty NIK means "keep it", because it is never shown. */
export function contactChanges(c: Contact, data: Guardian): UpdateGuardianRequest {
  const patch: UpdateGuardianRequest = {};
  if (c.fullName.trim() !== data.fullName) patch.fullName = c.fullName.trim();
  if (c.nik.trim()) patch.nik = c.nik.trim();
  const phone = c.phone ? phoneNumber(c.phone) : "";
  if (phone !== (data.phone ?? "")) patch.phone = phone || null;
  if (c.email.trim() !== (data.email ?? "")) patch.email = c.email.trim() || null;
  return patch;
}

export const identityLabel: Record<IdentityCheck, () => string> = {
  ktp: m.family_pin_ktp,
  kk: m.family_pin_kk,
  known_in_person: m.family_pin_known,
};

/** One repeated digit, or a run such as 012345 or 987654. The server refuses these too. */
export const easyPin = (pin: string) =>
  /^(\d)\1*$/.test(pin) || "0123456789".includes(pin) || "9876543210".includes(pin);

const refusals: Record<string, () => string> = {
  "pin-already-set": m.family_pin_exists,
  "pin-not-set": m.family_pin_missing,
  "pin-mismatch": m.family_pin_mismatch,
  "pin-too-simple": m.family_pin_simple,
  "guardian-exists": m.family_exists,
  "possible-duplicate-guardian": m.family_duplicate,
  "guardian-already-linked": m.family_linked,
  "match-token-invalid": m.family_expired,
  "link-ended": m.family_link_ended,
  "guardian-pin-missing": m.family_pin_missing,
  "guardian-has-no-visible-child": m.portal_access_no_child,
  "guardian-has-account": m.portal_access_has_account,
  "student-account-not-ready": m.student_account_not_ready,
  "student-has-account": m.student_account_exists,
  "rate-limited": m.family_limited,
};
export const problemCode = (error: unknown) =>
  error instanceof ApiError ? error.type?.split("/").pop() : undefined;

/** Explains a refusal in the app's own words; the server's text is never repeated. */
export function guardianProblem(error: unknown): string {
  const known = refusals[problemCode(error) ?? ""];
  if (known) return known();
  const text = studentProblem(error);
  if (text === m.pupil_error()) return m.family_error();
  return text === m.pupil_denied() ? m.family_denied() : text;
}
