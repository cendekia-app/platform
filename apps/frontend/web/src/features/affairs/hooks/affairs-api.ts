import {
  concludeConductReport,
  createAchievement,
  createClub,
  createConductReport,
  createCounsellingNote,
  discardAchievement,
  getClub,
  getClubMeeting,
  getConductPolicy,
  getCounselling,
  getPupilRecord,
  listAchievements,
  listAffairsPupils,
  listClubs,
  listConductReports,
  listCounselled,
  saveClubMeeting,
  saveClubMembers,
  saveConductPolicy,
  updateAchievement,
  updateClub,
  updateConductReport,
  updateCounsellingNote,
  type Achievement,
  type AchievementForm,
  type AchievementPage,
  type AffairsPupils,
  type Club,
  type ClubForm,
  type ClubList,
  type ClubMeeting,
  type ClubMeetingForm,
  type ClubUpdate,
  type ConductConclusion,
  type ConductPolicy,
  type ConductPolicyForm,
  type ConductReport,
  type ConductReportForm,
  type ConductReportPage,
  type CounselledPupils,
  type CounsellingFile,
  type CounsellingForm,
  type CounsellingText,
  type ListConductReportsParams,
  type PupilRecord,
} from "@cendekia/api-client/affairs";
import { listStaff } from "@cendekia/api-client/people";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

type Ref = { id: string; version: number };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is added twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});
const after = (cursor: string | undefined) => (cursor ? { cursor } : {});

export type ReportState = ListConductReportsParams["state"];

export const keys = {
  pupils: (unit: string, classId = "") => ["affairs", unit, "pupils", classId],
  policy: (unit: string) => ["affairs", unit, "policy"],
  reports: (unit: string) => ["affairs", unit, "reports"],
  record: (unit: string, id: string) => ["affairs", unit, "record", id],
  achievements: (unit: string) => ["affairs", unit, "achievements"],
  clubs: (unit: string) => ["affairs", unit, "clubs"],
  staff: (unit: string) => ["affairs", unit, "staff"],
  club: (unit: string, id: string) => ["affairs", unit, "club", id],
  meeting: (unit: string, id: string, day: string) => ["affairs", unit, "club", id, day],
  counselled: (unit: string) => ["affairs", unit, "counselled"],
  file: (unit: string, note: string) => ["affairs", unit, "file", note],
};

export const affairsApi = {
  /** The classes, and the pupils of one of them. */
  pupils: (unit: string, classId?: string) =>
    ok<AffairsPupils>(listAffairsPupils(classId ? { classId } : {}, json(unit))),

  policy: (unit: string) => ok<ConductPolicy>(getConductPolicy(json(unit))),
  savePolicy: (unit: string, version: number, body: ConductPolicyForm) =>
    ok<ConductPolicy>(saveConductPolicy(body, at(unit, version))),

  reports: (unit: string, state: ReportState, cursor?: string) =>
    ok<ConductReportPage>(
      listConductReports({ limit: 50, ...(state ? { state } : {}), ...after(cursor) }, json(unit)),
    ),
  report: (unit: string, key: string, body: ConductReportForm) =>
    ok<ConductReport>(createConductReport(body, once(unit, key))),
  saveReport: (unit: string, one: Ref, body: ConductReportForm) =>
    ok<ConductReport>(updateConductReport(one.id, body, at(unit, one.version))),
  conclude: (unit: string, one: Ref, body: ConductConclusion) =>
    ok<ConductReport>(concludeConductReport(one.id, body, at(unit, one.version))),
  record: (unit: string, studentId: string) =>
    ok<PupilRecord>(getPupilRecord(studentId, json(unit))),

  achievements: (unit: string, cursor?: string) =>
    ok<AchievementPage>(listAchievements({ limit: 50, ...after(cursor) }, json(unit))),
  addAchievement: (unit: string, key: string, body: AchievementForm) =>
    ok<Achievement>(createAchievement(body, once(unit, key))),
  saveAchievement: (unit: string, one: Ref, body: AchievementForm) =>
    ok<Achievement>(updateAchievement(one.id, body, at(unit, one.version))),
  discardAchievement: (unit: string, one: Ref) => discardAchievement(one.id, at(unit, one.version)),

  clubs: (unit: string) => ok<ClubList>(listClubs(json(unit))),
  club: (unit: string, id: string) => ok<Club>(getClub(id, json(unit))),
  addClub: (unit: string, key: string, body: ClubForm) =>
    ok<Club>(createClub(body, once(unit, key))),
  saveClub: (unit: string, one: Ref, body: ClubUpdate) =>
    ok<Club>(updateClub(one.id, body, at(unit, one.version))),
  saveMembers: (unit: string, one: Ref, studentIds: string[]) =>
    ok<Club>(saveClubMembers(one.id, { studentIds }, at(unit, one.version))),
  meeting: (unit: string, id: string, day: string) =>
    ok<ClubMeeting>(getClubMeeting(id, day, json(unit))),
  saveMeeting: (unit: string, id: string, day: string, body: ClubMeetingForm) =>
    ok<ClubMeeting>(saveClubMeeting(id, day, body, json(unit))),
  /** Saving a day replaces it, so the server refuses a new meeting on a day that already has one. */
  addMeeting: (unit: string, id: string, day: string, body: ClubMeetingForm) =>
    ok<ClubMeeting>(
      saveClubMeeting(id, day, body, { headers: { "X-Unit-ID": unit, "If-None-Match": "*" } }),
    ),

  /** Who may coach a club: everyone who works here now. */
  staff: async (unit: string) =>
    (
      await readAll<{ id: string; fullName: string }>((page) =>
        listStaff({ limit: 100, ...page }, json(unit)),
      )
    ).map(({ id, fullName }) => ({ id, name: fullName })),

  counselled: async (unit: string) =>
    (await ok<CounselledPupils>(listCounselled(json(unit)))).items,
  file: (unit: string, note: string) => ok<CounsellingFile>(getCounselling(note, json(unit))),
  addNote: (unit: string, key: string, body: CounsellingForm) =>
    ok<CounsellingFile>(createCounsellingNote(body, once(unit, key))),
  saveNote: (unit: string, one: Ref, body: CounsellingText) =>
    ok<CounsellingFile>(updateCounsellingNote(one.id, body, at(unit, one.version))),
};
