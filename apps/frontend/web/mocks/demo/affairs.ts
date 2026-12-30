import type {
  Achievement,
  AffairsPupil,
  AffairsPupils,
  AidRecord,
  Club,
  ClubList,
  ConductPolicy,
  ConductReport,
  CounsellingFile,
  PupilRecord,
} from "@cendekia/api-client/affairs";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";

// Synthetic student affairs to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/affairs";
const className = "4A";
const pupils = demoClassPupils()
  .filter(({ classGroupId }) => classGroupId === "demo-class-4a")
  .map(({ studentId, name, nis }): AffairsPupil => ({ id: studentId, name, nis }));
const pupil = (index: number) => pupils[index] ?? { id: "demo-pupil", name: "", nis: "" };

const late = { id: "demo-rule-1", title: "Terlambat masuk sekolah", points: 5 };
const phone = { id: "demo-rule-2", title: "Memakai gawai saat pelajaran", points: 10 };
const policy: ConductPolicy = {
  version: 2,
  rules: [late, phone, { id: "demo-rule-3", title: "Merusak barang sekolah", points: 25 }],
  steps: [
    { points: 25, action: "Berbicara dengan wali kelas" },
    { points: 50, action: "Memanggil orang tua atau wali" },
  ],
};

const report = {
  classId: "demo-class-4a",
  className,
  recordedAt: "2026-12-10T07:20:00+07:00",
  recordedByName: "Dedi Kurniawan",
  guidance: "",
  canEdit: false,
  canConclude: true,
  canRefer: true,
  version: 1,
};
const reports: ConductReport[] = [
  {
    ...report,
    id: "demo-report-1",
    pupil: pupil(2),
    rule: late,
    happenedOn: "2026-12-10",
    note: "Datang pukul 07.20, dua puluh menit setelah bel.",
  },
  {
    ...report,
    id: "demo-report-2",
    pupil: pupil(5),
    rule: phone,
    happenedOn: "2026-12-04",
    note: "Membuka gim saat pelajaran IPA.",
    outcome: "confirmed",
    guidance: "Gawai dititipkan ke wali kelas selama pelajaran.",
    concludedByName: "Yusuf Hakim",
  },
];

const achievements: Achievement[] = [
  {
    id: "demo-achievement-1",
    title: "Juara 2 futsal antarsekolah",
    organiser: "Dinas Pendidikan",
    level: "district",
    field: "sport",
    achievedOn: "2026-11-21",
    canEdit: true,
    version: 1,
    pupils: [1, 5, 7].map((index) => ({ pupil: pupil(index), className })),
  },
  {
    id: "demo-achievement-2",
    title: "Juara 1 lomba pidato",
    organiser: "Gugus sekolah",
    level: "subdistrict",
    field: "academic",
    achievedOn: "2026-10-28",
    canEdit: true,
    version: 1,
    pupils: [{ pupil: pupil(0), className }],
  },
];

const club: Club = {
  id: "demo-club",
  name: "Pramuka",
  coachId: "demo-staff",
  coachName: "Dedi Kurniawan",
  weekday: 5,
  startsAt: "14:00",
  endsAt: "15:30",
  place: "Lapangan",
  archived: false,
  canEdit: true,
  canManage: true,
  version: 1,
  members: pupils.slice(0, 12).map((one, index) => ({
    pupil: one,
    className,
    present: index % 5 === 3 ? 1 : 2,
    excused: index % 5 === 3 ? 1 : 0,
    absent: 0,
  })),
  meetings: [
    { day: "2026-12-11", activity: "Tali-temali", present: 12, total: 12 },
    { day: "2026-12-04", activity: "Latihan baris-berbaris", present: 10, total: 12 },
  ],
};

const file: CounsellingFile = {
  pupil: pupil(3),
  className,
  notes: [
    {
      id: "demo-note",
      heldOn: "2026-12-08",
      field: "learning",
      note: "Sulit memulai tugas di rumah. Kami menyusun jadwal belajar tiga puluh menit.",
      followUp: "Melihat jadwalnya bersama-sama.",
      followUpOn: "2027-01-12",
      counsellorName: "Hana Prameswari",
      mine: true,
      version: 1,
    },
  ],
};

const aided = (index: number, rest: Partial<AidRecord>): AidRecord => ({
  id: `demo-aid-${index}`,
  studentId: pupil(index).id,
  name: pupil(index).name,
  nisn: `001234567${index}`,
  version: 1,
  source: "kemendikdasmen",
  period: "2026",
  ground: "Pemegang KIP",
  proposedOn: "2026-08-10",
  decision: "pending",
  ...rest,
});
const award = { decision: "awarded", decidedOn: "2026-10-05", amount: 450000 } as const;
const aid = [
  aided(1, {}),
  aided(3, award),
  aided(4, { ...award, activeOn: "2026-10-20" }),
  aided(6, { ...award, activeOn: "2026-10-20", receivedOn: "2026-11-02" }),
];

export const demoAffairsHandlers = [
  http.get(`${base}/aid`, () => HttpResponse.json({ items: aid })),
  http.get(`${base}/pupils`, ({ request }) => {
    const classId = new URL(request.url).searchParams.get("classId");
    return HttpResponse.json({
      classes: [{ id: "demo-class-4a", name: className, open: true }],
      pupils: classId === "demo-class-4a" ? pupils : [],
    } satisfies AffairsPupils);
  }),
  http.get(`${base}/pupils/:id/record`, ({ params }) => {
    const own = reports.filter((one) => one.pupil.id === params.id);
    const points = own.reduce((sum, { outcome, rule }) => sum + (outcome ? rule.points : 0), 0);
    return HttpResponse.json({
      pupil: pupils.find(({ id }) => id === params.id) ?? pupil(0),
      className,
      points,
      reports: own,
      achievements: achievements.filter((one) =>
        one.pupils.some((line) => line.pupil.id === params.id),
      ),
    } satisfies PupilRecord);
  }),
  http.get(`${base}/conduct/policy`, () => HttpResponse.json(policy)),
  http.get(`${base}/conduct/incidents`, ({ request }) => {
    const state = new URL(request.url).searchParams.get("state");
    return HttpResponse.json({
      items: reports.filter(({ outcome }) => !state || (state === "open") === !outcome),
    });
  }),
  http.get(`${base}/achievements`, () => HttpResponse.json({ items: achievements })),
  http.get(`${base}/clubs`, () =>
    HttpResponse.json({
      canManage: true,
      items: [{ ...club, members: club.members.length }],
    } satisfies ClubList),
  ),
  http.get(`${base}/clubs/:id`, () => HttpResponse.json(club)),
  http.get(`${base}/clubs/:id/meetings/:day`, ({ params }) => {
    const found = club.meetings.find(({ day }) => day === params.day);
    if (!found)
      return HttpResponse.json(
        { type: "https://cendekia.app/problems/not-found", title: "Data tidak ada", status: 404 },
        { status: 404 },
      );
    return HttpResponse.json({
      ...found,
      marks: club.members.map((member, index) => ({
        pupil: member.pupil,
        state: index < found.present ? "present" : "excused",
      })),
    });
  }),
  http.get(`${base}/counselling`, () =>
    HttpResponse.json({
      items: file.notes.map(({ id, field, heldOn, followUpOn }) => ({
        noteId: id,
        pupil: file.pupil,
        className,
        field,
        heldOn,
        followUpOn,
        notes: file.notes.length,
      })),
    }),
  ),
  http.get(`${base}/counselling/notes/:id`, () => HttpResponse.json(file)),
];
