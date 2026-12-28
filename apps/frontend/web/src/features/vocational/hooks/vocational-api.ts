import { listStaff, type StaffSummary } from "@cendekia/api-client/people";
import {
  cancelCompetencyTest,
  cancelPlacement,
  type CompetencyResultForm,
  type CompetencyTest,
  type CompetencyTestForm,
  type CompetencyTestPage,
  type CompetencyTestRef,
  type CompetencyTests,
  createCompetencyTest,
  createPartner,
  createPlacements,
  createVacancy,
  getCompetencyTest,
  getPlacement,
  type InternshipAssessmentForm,
  listCompetencyTests,
  listPartners,
  listPlacements,
  type PartnerForm,
  type PlacementChange,
  type PlacementForm,
  readJournalEntries,
  recordVisit,
  setAssessment,
  setCompetencyResults,
  updateCompetencyTest,
  updatePartner,
  updatePlacement,
  updateVacancy,
  type VacancyChange,
  type VisitForm,
  type VocationalPartner,
  type VocationalPartners,
  type VocationalPlacementPage,
  type VocationalPlacements,
  type VocationalVacancy,
} from "@cendekia/api-client/vocational";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import { unreadOf } from "../model/standing";

/** Nothing about a pupil may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
const at = (unit: string, version = 0) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["vocational", unit],
  partners: (unit: string) => ["vocational", unit, "partners"],
  placements: (unit: string) => ["vocational", unit, "placements"],
  placement: (unit: string, id: string) => ["vocational", unit, "placement", id],
  tests: (unit: string) => ["vocational", unit, "tests"],
  test: (unit: string, id: string) => ["vocational", unit, "test", id],
  staff: (unit: string) => ["vocational", unit, "staff"],
};

export const vocationalApi = {
  partners: (unit: string) => ok<VocationalPartners>(listPartners(json(unit))),
  savePartner: (unit: string, form: PartnerForm, partner?: VocationalPartner) =>
    ok(
      partner
        ? updatePartner(partner.id, form, at(unit, partner.version))
        : createPartner(form, json(unit)),
    ),
  saveVacancy: (
    unit: string,
    partnerId: string,
    { closed, ...form }: VacancyChange,
    vacancy?: VocationalVacancy,
  ) =>
    ok(
      vacancy
        ? updateVacancy(vacancy.id, { ...form, closed }, at(unit, vacancy.version))
        : createVacancy({ ...form, partnerId }, json(unit)),
    ),
  placements: (unit: string) => ok<VocationalPlacements>(listPlacements(read(unit))),
  placement: (unit: string, id: string) =>
    ok<VocationalPlacementPage>(getPlacement(id, read(unit))),
  place: (unit: string, form: PlacementForm) => createPlacements(form, json(unit)),
  changePlacement: (
    unit: string,
    { id, version }: VocationalPlacementPage,
    form: PlacementChange,
  ) => updatePlacement(id, form, at(unit, version)),
  cancelPlacement: (unit: string, id: string, reason: string) =>
    cancelPlacement(id, { reason }, json(unit)),
  markRead: (unit: string, page: VocationalPlacementPage) =>
    readJournalEntries(page.id, { items: unreadOf(page) }, json(unit)),
  visit: (unit: string, placement: string, day: string, form: VisitForm) =>
    recordVisit(placement, day, form, json(unit)),
  /** Version 0 records the first one. */
  assess: (
    unit: string,
    { id, assessment }: VocationalPlacementPage,
    form: InternshipAssessmentForm,
  ) => setAssessment(id, form, at(unit, assessment?.version)),
  tests: (unit: string) => ok<CompetencyTests>(listCompetencyTests(json(unit))),
  test: (unit: string, id: string) => ok<CompetencyTestPage>(getCompetencyTest(id, read(unit))),
  saveTest: async (unit: string, form: CompetencyTestForm, test?: CompetencyTest) => {
    if (!test) return (await ok<CompetencyTestRef>(createCompetencyTest(form, json(unit)))).id;
    await updateCompetencyTest(test.id, form, at(unit, test.version));
    return test.id;
  },
  cancelTest: (unit: string, id: string, reason: string) =>
    cancelCompetencyTest(id, { reason }, json(unit)),
  judge: (unit: string, { id, version }: CompetencyTestPage, items: CompetencyResultForm[]) =>
    setCompetencyResults(id, { items }, at(unit, version)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
};
