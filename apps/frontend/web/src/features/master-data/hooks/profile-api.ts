import { createUpload } from "@cendekia/api-client/document";
import {
  getUnitProfile,
  updateUnitProfile,
  getLetterheadPreview,
  listOfficialAppointments,
  createOfficialAppointment,
  updateOfficialAppointment,
  cancelOfficialAppointment,
  type OfficialAppointment,
  type OfficialAppointmentPosition,
  type UpdateUnitProfileRequest,
} from "@cendekia/api-client/org";
import { listStaff } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

import { allPages } from "~/api/all-pages";
import { FormError } from "~/api/errors";

import { field, logoIssue, officialChange } from "../model/profile-form";

const scope = (unit: string) => ({ "X-Unit-ID": unit });
const versioned = (unit: string, version: number) => ({
  headers: { ...scope(unit), "If-Match": '"' + version + '"' },
});
const create = (unit: string) => ({
  headers: { ...scope(unit), "Idempotency-Key": crypto.randomUUID() },
});
export async function readProfile(unit: string) {
  const result = await getUnitProfile({ headers: scope(unit) });
  if (result.status !== 200) throw new Error("getUnitProfile");
  return result.data;
}
export async function saveProfile(unit: string, version: number, change: UpdateUnitProfileRequest) {
  const result = await updateUnitProfile(change, versioned(unit, version));
  if (result.status !== 200) throw new Error("updateUnitProfile");
  return result.data;
}

export async function uploadLogo(unit: string, version: number, file: File) {
  const issue = logoIssue(file);
  if (issue === "too_large") throw new FormError(m.school_logo_size());
  if (file.type !== "image/png" && file.type !== "image/jpeg")
    throw new FormError(m.school_logo_type());
  const result = await createUpload(
    { purpose: "unit_logo", contentType: file.type, sizeBytes: file.size },
    create(unit),
  );
  if (result.status !== 201) throw new Error("createUpload");
  const { id, method, headers, uploadUrl } = result.data;
  // Only the signed storage headers go to the object store. The browser sets Content-Length.
  const signed = new Headers(headers);
  signed.delete("Content-Length");
  const put = await fetch(uploadUrl, {
    method,
    headers: signed,
    body: file,
    credentials: "omit",
    referrerPolicy: "no-referrer",
  });
  if (!put.ok) throw new Error("upload");
  return saveProfile(unit, version, { logoUploadId: id });
}

export async function preview(unit: string) {
  const tab = window.open("about:blank", "_blank");
  if (!tab) throw new FormError(m.school_popup());
  tab.opener = null;
  try {
    const result = await getLetterheadPreview({
      headers: { ...scope(unit), Accept: "application/pdf" },
    });
    if (result.status !== 200 || !(result.data instanceof Blob)) throw new Error("preview");
    const url = URL.createObjectURL(result.data);
    window.setTimeout(() => URL.revokeObjectURL(url), 60000);
    tab.location.replace(url);
  } catch (error) {
    tab.close();
    throw error;
  }
}

export const appointments = (unit: string) =>
  allPages(async (cursor) => {
    const result = await listOfficialAppointments({ cursor, limit: 100 }, { headers: scope(unit) });
    if (result.status !== 200) throw new Error("listOfficialAppointments");
    return result.data;
  });
export const staffOptions = (unit: string) =>
  allPages(async (cursor) => {
    const result = await listStaff({ cursor, limit: 100 }, { headers: scope(unit) });
    if (result.status !== 200) throw new Error("listStaff");
    return result.data;
  });
export type Editor =
  | { kind: "new"; position: OfficialAppointmentPosition }
  | { kind: "correct" | "cancel"; row: OfficialAppointment };
export async function writeOfficial(unit: string, editor: Editor, form: FormData) {
  if (editor.kind === "new") {
    const { identifier, identifierEvidenceRef } = officialChange(form);
    await createOfficialAppointment(
      {
        name: field(form, "name"),
        effectiveFrom: field(form, "from"),
        position: editor.position,
        staffId: field(form, "staff") || undefined,
        identifier: identifier ?? undefined,
        identifierEvidenceRef,
      },
      create(unit),
    );
    return;
  }
  const options = versioned(unit, editor.row.version);
  if (editor.kind === "cancel") await cancelOfficialAppointment(editor.row.id, options);
  else await updateOfficialAppointment(editor.row.id, officialChange(form), options);
}
