import { getUnitProfile, type UnitProfile } from "@cendekia/api-client/org";
import {
  blockIdentityCard,
  issueIdentityCards,
  listIdentityCards,
  listStaff,
  replaceIdentityCard,
  type IdentityCard,
  type IdentityCardList,
  type PrintableCard,
  type PrintableCardList,
  type StaffSummary,
} from "@cendekia/api-client/people";
import {
  listClassGroups,
  listEnrolments,
  listSchoolYears,
  type ClassGroup,
  type Enrolment,
  type SchoolYear,
} from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import {
  batches,
  currentSemester,
  type Holder,
  type HolderKind,
  type StopReason,
} from "../model/card";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["identity-cards", unit],
  classes: (unit: string) => ["identity-cards", unit, "classes"],
  school: (unit: string) => ["identity-cards", unit, "school"],
  holders: (unit: string, kind: HolderKind, classGroup?: string) => [
    "identity-cards",
    unit,
    "holders",
    kind,
    classGroup,
  ],
};

async function withCards(unit: string, kind: HolderKind, people: Holder[]): Promise<Holder[]> {
  const lists = await Promise.all(
    batches(people).map((part) =>
      ok<IdentityCardList>(
        listIdentityCards({ holderKind: kind, holderId: part.map(({ id }) => id) }, json(unit)),
      ),
    ),
  );
  const cards = new Map(lists.flatMap(({ items }) => items.map((card) => [card.holderId, card])));
  return people
    .map((person) => Object.assign({}, person, { card: cards.get(person.id) }))
    .toSorted((a, b) => a.name.localeCompare(b.name, "id"));
}

export const cardsApi = {
  /** The classes of the running year, and the semester whose students they hold now. */
  classes: async (unit: string, today: string) => {
    const term = currentSemester(
      await readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit))),
      today,
    );
    if (!term) return { semesterId: "", items: [] };
    const groups = await readAll<ClassGroup>((page) =>
      listClassGroups({ limit: 100, schoolYearId: term.yearId, ...page }, json(unit)),
    );
    return {
      semesterId: term.semesterId,
      items: groups.toSorted((a, b) => a.name.localeCompare(b.name, "id", { numeric: true })),
    };
  },
  school: (unit: string) => ok<UnitProfile>(getUnitProfile(json(unit))),
  students: async (unit: string, semesterId: string, classGroupId: string) => {
    const rows = await readAll<Enrolment>((page) =>
      listEnrolments(
        { limit: 100, semesterId, classGroupId, status: "active", ...page },
        json(unit),
      ),
    );
    return withCards(
      unit,
      "student",
      rows.map((row) => ({ id: row.studentId, name: row.studentName, number: row.studentNis })),
    );
  },
  staff: async (unit: string) => {
    const rows = await readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    );
    return withCards(
      unit,
      "staff",
      rows.map((row) => ({ id: row.id, name: row.fullName, number: row.nip })),
    );
  },
  /** Gives everybody without a working card a new one, and reads the codes to print. The server records the read. */
  print: async (unit: string, kind: HolderKind, holders: string[]) => {
    const lists = await Promise.all(
      batches(holders).map((holderIds) =>
        ok<PrintableCardList>(issueIdentityCards({ holderKind: kind, holderIds }, json(unit))),
      ),
    );
    return lists.flatMap(({ items }) => items);
  },
  block: (unit: string, card: IdentityCard, reason: StopReason) =>
    ok<IdentityCard>(blockIdentityCard(card.id, { reason }, at(unit, card.version))),
  replace: (unit: string, card: IdentityCard, reason: StopReason) =>
    ok<PrintableCard>(replaceIdentityCard(card.id, { reason }, at(unit, card.version))),
};
