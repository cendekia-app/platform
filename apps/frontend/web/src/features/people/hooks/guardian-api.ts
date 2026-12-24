import {
  createGuardian,
  endGuardianLink,
  getGuardian,
  linkGuardian,
  listGuardians,
  listStudentGuardians,
  matchGuardians,
  resetGuardianPin,
  setGuardianPin,
  updateGuardian,
  updateGuardianLink,
  type CreateGuardianRequest,
  type GuardianLink,
  type UpdateGuardianLinkRequest,
  type UpdateGuardianRequest,
} from "@cendekia/api-client/people";

import { allPages } from "~/api/all-pages";
import { problemCode } from "~/api/errors";

import type { Identifier, IdentityCheck, Relation } from "../model/guardian";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const keyed = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});
const versioned = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": '"' + version + '"' },
});

export async function guardians(
  unit: string,
  search: string,
  cursor?: string,
  unverified?: boolean,
) {
  const result = await listGuardians(
    {
      q: search || undefined,
      cursor,
      limit: 20,
      authority: unverified ? "unverified" : undefined,
    },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listGuardians");
  return result.data;
}

/** An audited read: the answer holds the guardian's phone, email and masked NIK. */
export async function guardian(unit: string, id: string) {
  const result = await getGuardian(id, scope(unit));
  if (result.status !== 200) throw new Error("getGuardian");
  return result.data;
}

export const studentGuardians = (unit: string, student: string, includeEnded: boolean) =>
  allPages(async (cursor) => {
    const result = await listStudentGuardians(
      student,
      { cursor, includeEnded, limit: 100 },
      scope(unit),
    );
    if (result.status !== 200) throw new Error("listStudentGuardians");
    return result.data;
  });

/** Searches the whole foundation; no match is an answer, not a failure. */
export async function findGuardians(unit: string, identifier: Identifier) {
  try {
    const result = await matchGuardians(identifier, scope(unit));
    if (result.status !== 200) throw new Error("matchGuardians");
    return result.data.items;
  } catch (error) {
    if (problemCode(error) === "no-guardian-match") return [];
    throw error;
  }
}

export async function register(unit: string, body: CreateGuardianRequest, key: string) {
  await createGuardian(body, keyed(unit, key));
}

export async function link(
  unit: string,
  student: string,
  body: Relation & ({ matchToken: string } | { guardianId: string }),
  key: string,
) {
  await linkGuardian(student, body, keyed(unit, key));
}

export async function editGuardian(
  unit: string,
  row: { id: string; version: number },
  body: UpdateGuardianRequest,
) {
  await updateGuardian(row.id, body, versioned(unit, row.version));
}

export async function editLink(unit: string, row: GuardianLink, body: UpdateGuardianLinkRequest) {
  await updateGuardianLink(row.id, body, versioned(unit, row.version));
}

export async function endLink(unit: string, row: GuardianLink, reason: string) {
  await endGuardianLink(row.id, { reason }, versioned(unit, row.version));
}

/** The digits live in this one request; nothing here keeps, logs or caches them. */
export async function savePin(
  unit: string,
  id: string,
  pin: { first: string; second: string },
  check: IdentityCheck | undefined,
  signal: AbortSignal,
) {
  const body = { pin: pin.first, pinConfirmation: pin.second };
  const options = { ...keyed(unit, crypto.randomUUID()), signal, cache: "no-store" as const };
  if (check) await resetGuardianPin(id, { ...body, identityCheck: check }, options);
  else await setGuardianPin(id, body, options);
}
