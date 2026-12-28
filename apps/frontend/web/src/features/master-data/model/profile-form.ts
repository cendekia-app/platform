import { ApiError } from "@cendekia/api-client";
import {
  OfficialIdentifierKind,
  UnitProfileTimeZone,
  type UpdateUnitProfileRequest,
  type UpdateOfficialAppointmentRequest,
} from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";
import { phoneNumber } from "~/lib/phone";

export type ProfileAccess = Record<
  "read" | "edit" | "upload" | "officials" | "create" | "correct" | "cancel" | "staff",
  boolean
>;

export function field(form: FormData, key: string) {
  const value = form.get(key);
  return typeof value === "string" ? value.trim() : "";
}
export function normalPhone(raw: string) {
  if (!raw) return null;
  const phone = phoneNumber(raw);
  if (!/^\+62[1-9]\d{7,11}$/.test(phone)) throw new FormError(m.school_phone_invalid());
  return phone;
}

export function profileChange(form: FormData): UpdateUnitProfileRequest {
  const text = (key: string) => field(form, key);
  const address = {
    street: text("street"),
    village: text("village"),
    district: text("district"),
    regency: text("regency"),
    province: text("province"),
    postalCode: text("postalCode"),
  };
  return {
    address: Object.values(address).some(Boolean) ? address : null,
    phone: normalPhone(text("phone")),
    email: text("email") || null,
    website: text("website") || null,
    letterheadTagline: text("tagline") || null,
    timeZone: Object.values(UnitProfileTimeZone).find((z) => z === text("zone")),
  };
}

export function officialChange(form: FormData): UpdateOfficialAppointmentRequest {
  const change: UpdateOfficialAppointmentRequest = { name: field(form, "name") };
  if (field(form, "from")) change.effectiveFrom = field(form, "from");
  const value = field(form, "identifier");
  const kind = Object.values(OfficialIdentifierKind).find((k) => k === field(form, "kind"));
  if (value && kind) {
    change.identifier = { kind, value };
    change.identifierEvidenceRef = field(form, "evidence") || undefined;
  }
  return change;
}

export function logoIssue(file: Pick<File, "size" | "type">) {
  if (file.type !== "image/png" && file.type !== "image/jpeg") return "wrong_type";
  if (file.size > 1048576) return "too_large";
  return undefined;
}

export function profileError(error: unknown) {
  if (error instanceof FormError) return error.message;
  if (!(error instanceof ApiError)) return m.period_error();
  if (error.status === 412) return m.school_conflict();
  const code = error.type?.split("/").pop();
  switch (code === "logo-invalid" ? error.errors[0]?.message : code) {
    case "wrong_type":
    case "upload-type-not-allowed":
      return m.school_logo_type();
    case "too_large":
    case "upload-too-large":
      return m.school_logo_size();
    case "expired":
      return m.school_expired();
    case "appointment-in-effect":
      return m.school_in_effect();
    case "appointment-out-of-order":
      return m.school_order();
    default:
      return error.title;
  }
}
