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
import { uncachedJson, jsonAtVersion } from "~/api/unit-requests";

import { unreadOf } from "../model/standing";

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
        ? updatePartner(partner.id, form, jsonAtVersion(unit, partner.version))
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
        ? updateVacancy(vacancy.id, { ...form, closed }, jsonAtVersion(unit, vacancy.version))
        : createVacancy({ ...form, partnerId }, json(unit)),
    ),
  placements: (unit: string) => ok<VocationalPlacements>(listPlacements(uncachedJson(unit))),
  placement: (unit: string, id: string) =>
    ok<VocationalPlacementPage>(getPlacement(id, uncachedJson(unit))),
  place: (unit: string, form: PlacementForm) => createPlacements(form, json(unit)),
  changePlacement: (
    unit: string,
    { id, version }: VocationalPlacementPage,
    form: PlacementChange,
  ) => updatePlacement(id, form, jsonAtVersion(unit, version)),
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
  ) => setAssessment(id, form, jsonAtVersion(unit, assessment?.version ?? 0)),
  tests: (unit: string) => ok<CompetencyTests>(listCompetencyTests(json(unit))),
  test: (unit: string, id: string) =>
    ok<CompetencyTestPage>(getCompetencyTest(id, uncachedJson(unit))),
  saveTest: async (unit: string, form: CompetencyTestForm, test?: CompetencyTest) => {
    if (!test) return (await ok<CompetencyTestRef>(createCompetencyTest(form, json(unit)))).id;
    await updateCompetencyTest(test.id, form, jsonAtVersion(unit, test.version));
    return test.id;
  },
  cancelTest: (unit: string, id: string, reason: string) =>
    cancelCompetencyTest(id, { reason }, json(unit)),
  judge: (unit: string, { id, version }: CompetencyTestPage, items: CompetencyResultForm[]) =>
    setCompetencyResults(id, { items }, jsonAtVersion(unit, version)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
};
