import {
  checkOnwardPupils,
  getCentralPage,
  getFoundationAdmissions,
  listOnwardApplications,
  listOnwardWaves,
  listSharedForms,
  saveCentralPage,
  sendOnwardApplications,
  shareForm,
  showCentralPage,
  type CentralPage,
  type FoundationAdmissions,
  type OnwardPupils,
  type OnwardResults,
  type OnwardWave,
  type OnwardWaves,
  type PublicCentralPage,
  type SharedForm,
  type SharedForms,
} from "@cendekia/api-client/admission";

import { readClasses, readClassMembers } from "~/api/class-members";
import { json, ok } from "~/api/desk-requests";

import { chunksOf, mostAtOnce, type Candidate } from "../model/central";

const onward = (unit: string) => ["admission", unit, "onward"];

export const centralKeys = {
  page: (unit: string) => ["admission", unit, "central-page"],
  shared: (unit: string) => ["admission", unit, "shared-forms"],
  onward,
  waves: (unit: string) => [...onward(unit), "waves"],
  classes: (unit: string) => [...onward(unit), "classes"],
  candidates: (unit: string, wave: string, group: string) => [
    ...onward(unit),
    "candidates",
    wave,
    group,
  ],
  overview: (foundation: string) => ["admission", "foundation", foundation],
};

/** Between the schools of one foundation (spec 0057). */
export const centralApi = {
  publicPage: (address: string) =>
    ok<PublicCentralPage>(showCentralPage(address, { cache: "no-store" })),
  page: (unit: string) => ok<CentralPage>(getCentralPage(json(unit))),
  savePage: (unit: string, page: CentralPage) => ok<CentralPage>(saveCentralPage(page, json(unit))),
  /** What the office shares; for the office itself, everything it can share. */
  shared: async (unit: string) => (await ok<SharedForms>(listSharedForms(json(unit)))).items,
  share: async (unit: string, { id, schoolId }: SharedForm, shared: boolean) =>
    (await ok<SharedForms>(shareForm(id, { schoolId, shared }, json(unit)))).items,
  sent: async (unit: string) => (await ok<OnwardPupils>(listOnwardApplications(json(unit)))).items,
  waves: async (unit: string) => (await ok<OnwardWaves>(listOnwardWaves(json(unit)))).items,
  classes: readClasses,
  /** The pupils of a class, each with what keeps them from going to the wave. */
  async candidates(
    unit: string,
    wave: OnwardWave,
    semester: string,
    group: string,
  ): Promise<Candidate[]> {
    const members = await readClassMembers(unit, semester, group);
    const checks = await Promise.all(
      chunksOf(
        members.map(({ studentId }) => studentId),
        mostAtOnce,
      ).map((studentId) =>
        ok<OnwardResults>(
          checkOnwardPupils({ schoolId: wave.schoolId, intakeId: wave.id, studentId }, json(unit)),
        ),
      ),
    );
    const gaps = new Map(
      checks.flatMap(({ items }) => items.map(({ studentId, gap }) => [studentId, gap] as const)),
    );
    return members.map(({ studentId, studentName }) => ({
      id: studentId,
      name: studentName,
      gap: gaps.get(studentId),
    }));
  },
  send: async (unit: string, key: string, wave: OnwardWave, studentIds: string[]) =>
    (
      await ok<OnwardResults>(
        sendOnwardApplications(
          { schoolId: wave.schoolId, intakeId: wave.id, consent: true, studentIds },
          { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
        ),
      )
    ).items,
  overview: async (foundation: string) =>
    (
      await ok<FoundationAdmissions>(
        getFoundationAdmissions({ headers: { "X-Foundation-ID": foundation } }),
      )
    ).schools,
};
