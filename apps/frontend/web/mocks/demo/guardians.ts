import type {
  CreateGuardianRequest,
  FirstLink,
  Guardian,
  GuardianLink,
  GuardianMatchRequest,
  LinkGuardianRequest,
  ResetPINRequest,
  SetPINRequest,
  UpdateGuardianLinkRequest,
  UpdateGuardianRequest,
} from "@cendekia/api-client/people";
import { http, HttpResponse } from "msw";

import { directory } from "./students";

const path = "*/api/v1/people/guardians";
const links = "*/api/v1/people/guardian-links";
type Person = Omit<Guardian, "links" | "linkedStudentCount" | "nikMasked"> & { nik?: string };
type Unit = { people: Person[]; links: GuardianLink[] };

/** A synthetic guardian of a sibling unit, found only by an exact number. */
const sibling: Person = {
  id: "demo-guardian-sibling",
  fullName: "Wati Contoh",
  nik: "3201234567890001",
  phone: "+6281234567890",
  pinStatus: "locked",
  pinLockedUntil: "2027-01-12T03:45:00Z",
  version: 1,
};
const units = new Map<string, Unit>();
const tokens = new Map<string, Person>();

const problem = (code: string, status: number) =>
  HttpResponse.json(
    { type: "https://cendekia.app/problems/" + code, title: code, status },
    { status },
  );
const stale = (request: Request, version: number) =>
  request.headers.get("If-Match") !== '"' + version + '"';
const mask = (name: string) =>
  name
    .split(" ")
    .map((word) => word.charAt(0) + "*".repeat(word.length - 1))
    .join(" ");

function open(
  unit: Unit,
  person: Person,
  first: FirstLink,
  authority: Partial<GuardianLink> = { authorityStatus: "unverified" },
): GuardianLink {
  if (first.isPrimary) demote(unit, first.studentId);
  const row: GuardianLink = {
    id: crypto.randomUUID(),
    guardianId: person.id,
    guardianName: person.fullName,
    studentId: first.studentId,
    relationship: first.relationship,
    isPrimary: first.isPrimary,
    startedAt: new Date().toISOString(),
    ...authority,
    version: 1,
  };
  if (!unit.people.includes(person)) unit.people.push(person);
  unit.links.push(row);
  return row;
}
function demote(unit: Unit, studentId: string) {
  for (const row of unit.links)
    if (row.studentId === studentId && row.isPrimary)
      Object.assign(row, { isPrimary: false, version: row.version + 1 });
}
function family(request: Request): Unit {
  const id = request.headers.get("X-Unit-ID") ?? "";
  let unit = units.get(id);
  if (!unit) {
    unit = { people: [], links: [] };
    units.set(id, unit);
    const student = directory(request)[0];
    if (student)
      open(
        unit,
        {
          id: "demo-guardian-mother",
          fullName: "Ibu Contoh",
          nik: "3201234567890003",
          phone: "+6281200000001",
          pinStatus: "not_set",
          version: 1,
        },
        { studentId: student.id, relationship: "mother", isPrimary: true },
        {
          authorityId: "demo-authority",
          authorityStatus: "verified",
          authorityDocument: "family_card",
          authorityCheckedAt: "2026-07-13T02:00:00Z",
        },
      );
  }
  return unit;
}
function detail(request: Request, { nik, ...person }: Person): Guardian {
  const names = new Map(directory(request).map((row) => [row.id, row.fullName]));
  const own = family(request)
    .links.filter((row) => row.guardianId === person.id && !row.endedAt)
    .map((row) => Object.assign(row, { studentName: names.get(row.studentId) }));
  return {
    ...person,
    nikMasked: nik && "************" + nik.slice(-4),
    links: own,
    linkedStudentCount: own.length,
  };
}
/** Records only that a PIN exists; the demo never stores the digits. */
function keepPin(person: Person, { pin, pinConfirmation }: SetPINRequest) {
  if (pin !== pinConfirmation) return problem("pin-mismatch", 422);
  Object.assign(person, { pinStatus: "active", pinLockedUntil: undefined });
  return HttpResponse.json({ guardianId: person.id, pinStatus: "active" });
}
/** Guardians with an active link in the unit; the others exist only for an exact search. */
const visible = (request: Request) =>
  family(request)
    .people.map((person) => detail(request, person))
    .filter((person) => person.linkedStudentCount);

export const demoGuardianHandlers = [
  http.get(path, ({ request }) => {
    const q = new URL(request.url).searchParams.get("q")?.toLowerCase() ?? "";
    const unchecked = new URL(request.url).searchParams.get("authority") === "unverified";
    const items = visible(request)
      .filter((row) => !unchecked || row.links.some((link) => link.authorityStatus !== "verified"))
      .filter((row) => row.fullName.toLowerCase().startsWith(q))
      .map(({ id, fullName, linkedStudentCount, pinStatus, version }) => ({
        id,
        fullName,
        linkedStudentCount,
        pinStatus,
        version,
      }));
    return HttpResponse.json({ items });
  }),
  http.get(path + "/:id", ({ request, params }) => {
    const row = visible(request).find((person) => person.id === params.id);
    return row ? HttpResponse.json(row) : problem("not-found", 404);
  }),
  http.post(path + "/match", async ({ request }) => {
    const { nik, phone } = (await request.json()) as GuardianMatchRequest;
    const here = family(request);
    const found = [...new Set([...here.people, sibling])].filter((person) =>
      nik ? person.nik === nik : person.phone === phone,
    );
    if (!found.length) return problem("no-guardian-match", 404);
    return HttpResponse.json({
      items: found.map((person) => {
        const matchToken = crypto.randomUUID();
        tokens.set(matchToken, person);
        const linkedInThisUnit = here.links.some(
          (row) => row.guardianId === person.id && !row.endedAt,
        );
        return {
          matchToken,
          maskedName: mask(person.fullName),
          linkedInThisUnit,
          guardianId: linkedInThisUnit ? person.id : undefined,
        };
      }),
    });
  }),
  http.post(path, async ({ request }) => {
    const body = (await request.json()) as CreateGuardianRequest;
    const here = family(request);
    const everyone = [...here.people, sibling];
    if (body.nik && everyone.some((person) => person.nik === body.nik))
      return problem("guardian-exists", 409);
    if (
      body.phone &&
      !body.acknowledgePossibleDuplicate &&
      everyone.some((person) => person.phone === body.phone)
    )
      return problem("possible-duplicate-guardian", 422);
    const { fullName, nik, phone, email, link } = body;
    const person: Person = {
      id: crypto.randomUUID(),
      fullName,
      nik,
      phone,
      email,
      pinStatus: "not_set",
      version: 1,
    };
    open(here, person, link);
    return HttpResponse.json(detail(request, person), { status: 201 });
  }),
  http.patch(path + "/:id", async ({ request, params }) => {
    const here = family(request);
    const person = here.people.find((row) => row.id === params.id);
    if (!person) return problem("not-found", 404);
    if (stale(request, person.version)) return problem("version-conflict", 412);
    const body = (await request.json()) as UpdateGuardianRequest;
    for (const field of ["fullName", "nik", "phone", "email"] as const)
      if (field in body) Object.assign(person, { [field]: body[field] ?? undefined });
    person.version++;
    for (const row of here.links)
      if (row.guardianId === person.id) row.guardianName = person.fullName;
    return HttpResponse.json(detail(request, person));
  }),
  http.post(path + "/:id/pin", async ({ request, params }) => {
    const person = family(request).people.find((row) => row.id === params.id);
    if (!person) return problem("not-found", 404);
    if (person.pinStatus !== "not_set") return problem("pin-already-set", 409);
    return keepPin(person, (await request.json()) as SetPINRequest);
  }),
  http.post(path + "/:id/pin/reset", async ({ request, params }) => {
    const person = family(request).people.find((row) => row.id === params.id);
    if (!person) return problem("not-found", 404);
    if (person.pinStatus === "not_set") return problem("pin-not-set", 409);
    return keepPin(person, (await request.json()) as ResetPINRequest);
  }),
  http.get("*/api/v1/people/students/:id/guardians", ({ request, params }) => {
    const ended = new URL(request.url).searchParams.get("includeEnded") === "true";
    const name = directory(request).find((row) => row.id === params.id)?.fullName;
    const items = family(request)
      .links.filter((row) => row.studentId === params.id && (ended || !row.endedAt))
      .map((row) => Object.assign(row, { studentName: name }))
      .toSorted((a, b) => Number(b.isPrimary) - Number(a.isPrimary));
    return HttpResponse.json({ items });
  }),
  http.post("*/api/v1/people/students/:id/guardians", async ({ request, params }) => {
    const { guardianId, matchToken, relationship, isPrimary } =
      (await request.json()) as LinkGuardianRequest;
    const here = family(request);
    const person = guardianId
      ? here.people.find(
          (row) =>
            row.id === guardianId &&
            here.links.some((link) => link.guardianId === row.id && !link.endedAt),
        )
      : tokens.get(matchToken ?? "");
    if (!person) return problem("match-token-invalid", 422);
    const studentId = String(params.id);
    const linked = here.links.some(
      (row) => row.guardianId === person.id && row.studentId === studentId && !row.endedAt,
    );
    if (linked) return problem("guardian-already-linked", 409);
    tokens.delete(matchToken ?? "");
    return HttpResponse.json(open(here, person, { studentId, relationship, isPrimary }), {
      status: 201,
    });
  }),
  http.patch(links + "/:id", async ({ request, params }) => {
    const here = family(request);
    const row = here.links.find((link) => link.id === params.id);
    if (!row) return problem("not-found", 404);
    if (row.endedAt) return problem("link-ended", 409);
    if (stale(request, row.version)) return problem("version-conflict", 412);
    const { relationship, isPrimary, authority, revokeAuthority } =
      (await request.json()) as UpdateGuardianLinkRequest;
    if (authority)
      Object.assign(row, {
        authorityId: crypto.randomUUID(),
        authorityStatus: "verified",
        authorityDocument: authority.document,
        authorityCheckedAt: new Date().toISOString(),
        authorityUntil: authority.validUntil ?? undefined,
      });
    if (revokeAuthority)
      Object.assign(row, {
        authorityStatus: "revoked",
        authorityDocument: undefined,
        authorityCheckedAt: undefined,
        authorityUntil: undefined,
      });
    if (isPrimary && !row.isPrimary) demote(here, row.studentId);
    Object.assign(row, {
      relationship: relationship ?? row.relationship,
      isPrimary: isPrimary ?? row.isPrimary,
      version: row.version + 1,
    });
    return HttpResponse.json(row);
  }),
  http.post(links + "/:id/end", ({ request, params }) => {
    const row = family(request).links.find((link) => link.id === params.id);
    if (!row) return problem("not-found", 404);
    if (row.endedAt) return problem("link-ended", 409);
    if (stale(request, row.version)) return problem("version-conflict", 412);
    Object.assign(row, {
      endedAt: new Date().toISOString(),
      isPrimary: false,
      version: row.version + 1,
    });
    return HttpResponse.json(row);
  }),
];
