import { createUpload } from "@cendekia/api-client/document";
import {
  getGuardian,
  getStaff,
  getStudent,
  listGuardians,
  listStaff,
  listStudentGuardians,
  listStudents,
} from "@cendekia/api-client/people";
import {
  completeDataSubjectRequest,
  createConsentDecision,
  createDataSubjectRequest,
  getCurrentPrivacyNotice,
  getDataSubjectRequest,
  listConsentDecisions,
  listConsentPurposes,
  listDataSubjectRequests,
  refuseDataSubjectRequest,
  startDataSubjectRequest,
  type ConsentDecisionCreate,
  type DataSubjectRequest,
  type DataSubjectRequestCreate,
} from "@cendekia/api-client/privacy";

import { allPages } from "~/api/all-pages";
import type { Found } from "~/components/directory/person-picker";
import { openPdf } from "~/lib/open-pdf";

import type { SubjectKind } from "../model/requests";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const keyed = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

async function requestPage(unit: string, status: DataSubjectRequest["status"], cursor?: string) {
  const result = await listDataSubjectRequests({ status, cursor, limit: 50 }, scope(unit));
  if (result.status !== 200) throw new Error("listDataSubjectRequests");
  return result.data;
}

/** Every request that still needs an answer, the one due first on top. */
export async function openRequests(unit: string) {
  const lists = await Promise.all(
    (["received", "in_progress"] as const).map((status) =>
      allPages((cursor) => requestPage(unit, status, cursor)),
    ),
  );
  return {
    items: lists.flat().toSorted((a, b) => Date.parse(a.dueAt) - Date.parse(b.dueAt)),
    nextCursor: undefined,
  };
}
export const closedRequests = (
  unit: string,
  status: "completed" | "refused",
  cursor: string | undefined,
) => requestPage(unit, status, cursor);

export async function request(unit: string, id: string) {
  const result = await getDataSubjectRequest(id, scope(unit));
  if (result.status !== 200) throw new Error("getDataSubjectRequest");
  return result.data;
}
export async function recordRequest(unit: string, key: string, body: DataSubjectRequestCreate) {
  await createDataSubjectRequest(body, keyed(unit, key));
}

export type Move = { to: "start" } | { to: "complete" | "refuse"; note: string };
export async function moveRequest(unit: string, id: string, move: Move) {
  if (move.to === "start") await startDataSubjectRequest(id, scope(unit));
  else if (move.to === "complete")
    await completeDataSubjectRequest(id, { note: move.note }, scope(unit));
  else await refuseDataSubjectRequest(id, { note: move.note }, scope(unit));
}

/** People of one kind whose name or number matches; the server decides what each reader may search. */
export async function findPeople(unit: string, kind: SubjectKind, q: string): Promise<Found[]> {
  const query = { q, limit: 8 };
  if (kind === "student") {
    const result = await listStudents(query, scope(unit));
    if (result.status !== 200) throw new Error("listStudents");
    return result.data.items.map(({ id, fullName, nis }) => ({ id, name: fullName, note: nis }));
  }
  if (kind === "guardian") {
    const result = await listGuardians(query, scope(unit));
    if (result.status !== 200) throw new Error("listGuardians");
    return result.data.items.map(({ id, fullName }) => ({ id, name: fullName }));
  }
  const result = await listStaff(query, scope(unit));
  if (result.status !== 200) throw new Error("listStaff");
  return result.data.items.map(({ id, fullName, nip }) => ({ id, name: fullName, note: nip }));
}

/** The name behind a request. Only the name is kept from the record. */
export async function subjectName(unit: string, kind: SubjectKind, id: string) {
  const read = { student: getStudent, guardian: getGuardian, staff: getStaff }[kind];
  const result = await read(id, scope(unit));
  if (result.status !== 200) throw new Error("subject");
  return result.data.fullName;
}

export async function currentNotice(unit: string) {
  const result = await getCurrentPrivacyNotice(scope(unit));
  if (result.status !== 200 || result.data instanceof Blob)
    throw new Error("getCurrentPrivacyNotice");
  return result.data;
}
export async function printNotice(unit: string, version: number) {
  const result = await getCurrentPrivacyNotice({
    headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
  });
  if (result.status !== 200) throw new Error("getCurrentPrivacyNotice");
  openPdf(result.data, `pemberitahuan-privasi-v${version}.pdf`);
}

/** What a child's consent card needs: the purposes, the guardians and each one's latest answer. */
export async function consentOf(unit: string, studentId: string) {
  const [purposes, links, latest] = await Promise.all([
    allPages(async (cursor) => {
      const result = await listConsentPurposes({ cursor, limit: 100 }, scope(unit));
      if (result.status !== 200) throw new Error("listConsentPurposes");
      return result.data;
    }),
    allPages(async (cursor) => {
      const result = await listStudentGuardians(
        studentId,
        { cursor, limit: 100, includeEnded: true },
        scope(unit),
      );
      if (result.status !== 200) throw new Error("listStudentGuardians");
      return result.data;
    }),
    allPages(async (cursor) => {
      const result = await listConsentDecisions(
        { studentId, latestOnly: true, cursor, limit: 100 },
        scope(unit),
      );
      if (result.status !== 200) throw new Error("listConsentDecisions");
      return result.data;
    }),
  ]);
  return { purposes, links, latest };
}

/** Sends the photo of the signed form to private storage and returns its upload ID. */
export async function uploadForm(unit: string, photo: Blob) {
  const result = await createUpload(
    { purpose: "privacy.consent_form", contentType: "image/jpeg", sizeBytes: photo.size },
    keyed(unit, crypto.randomUUID()),
  );
  if (result.status !== 201) throw new Error("createUpload");
  const { id, method, headers, uploadUrl } = result.data;
  // Only the signed storage headers go to the object store. The browser sets Content-Length.
  const signed = new Headers(headers);
  signed.delete("Content-Length");
  const sent = await fetch(uploadUrl, {
    method,
    headers: signed,
    body: photo,
    credentials: "omit",
    referrerPolicy: "no-referrer",
  });
  if (!sent.ok) throw new Error("upload");
  return id;
}
export async function recordConsent(unit: string, key: string, body: ConsentDecisionCreate) {
  await createConsentDecision(body, keyed(unit, key));
}
