import type {
  FoundationSchool,
  FoundationWave,
  IntakeCounts,
  OnwardClass,
  OnwardPupil,
  OnwardResult,
  OnwardResultGap,
  OnwardWave,
  PublicCentralPage,
} from "@cendekia/api-client/admission";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

// Synthetic schools that take in each other's pupils in mock mode. The server keeps the rules.
const path = "*/api/v1/admission";
const day = (offset: number) => formatIsoDate(new Date(Date.now() + offset * 86_400_000));
const schools = () => createDemoStore(scenario.tenants[0]!).read().units;
const schoolYear = "2027/2028";

const waves = (unit: string): OnwardWave[] => {
  const next = schools().find(({ id }) => id !== unit)!;
  const wave = { schoolId: next.id, schoolName: next.name, schoolYear, gradeLevel: "Kelas 1" };
  return [
    {
      ...wave,
      id: "demo-onward-own",
      name: "Jalur yayasan",
      ownPupils: true,
      endsOn: day(20),
      documents: ["birth_certificate", "family_card"],
      laterDocuments: [],
      steps: [],
      ownPapers: [],
      language: "id",
    },
    {
      ...wave,
      id: "demo-onward-open",
      name: "Gelombang 1",
      ownPupils: false,
      endsOn: day(48),
      documents: ["birth_certificate", "family_card"],
      laterDocuments: [],
      steps: [],
      ownPapers: [],
      language: "id",
    },
  ];
};

const sent = new Map<string, OnwardPupil[]>();
const sentBy = (unit: string) => {
  const rows = sent.get(unit) ?? [];
  sent.set(unit, rows);
  return rows;
};

/** Two pupils of a class miss something, so the screen shows what the office can repair. */
function gapOf(unit: string, wave: string, student: string): OnwardResultGap | undefined {
  if (sentBy(unit).some(({ intakeId, studentId }) => intakeId === wave && studentId === student))
    return "already_sent";
  const at = demoClassPupils().findIndex(({ studentId }) => studentId === student) % 9;
  return at === 4 ? "no_phone" : at === 7 ? "no_guardian" : undefined;
}

const unitOf = (request: Request) => request.headers.get("X-Unit-ID") ?? "";

function send(unit: string, { intakeId, studentIds }: OnwardClass): OnwardResult[] {
  const wave = waves(unit).find(({ id }) => id === intakeId)!;
  return studentIds.map((studentId, index) => {
    const gap = gapOf(unit, intakeId, studentId);
    if (gap) return { studentId, gap };
    sentBy(unit).unshift({
      id: `${intakeId}-${studentId}`,
      intakeId,
      studentId,
      studentName: demoClassPupils().find((row) => row.studentId === studentId)?.name ?? "",
      schoolName: wave.schoolName,
      waveName: wave.name,
      gradeLevel: wave.gradeLevel,
      schoolYear,
      byFamily: false,
      sentAt: new Date().toISOString(),
      state: "waiting",
    });
    return { studentId, code: `DEMO-${String(1000 + index)}-CNTH-${String(2000 + index)}` };
  });
}

const counts = (some: Partial<IntakeCounts>): IntakeCounts => ({
  registered: 0,
  ready: 0,
  offered: 0,
  reserve: 0,
  accepted: 0,
  enrolled: 0,
  declined: 0,
  withdrawn: 0,
  expired: 0,
  ...some,
});

function overview(): FoundationSchool[] {
  const wave = (id: string, more: Partial<FoundationWave>): FoundationWave => ({
    id,
    name: "Gelombang 1",
    schoolYear,
    gradeLevel: "Kelas 1",
    ownPupils: false,
    status: "open",
    opensOn: day(-20),
    endsOn: day(30),
    seats: 56,
    counts: counts({}),
    waitingOnline: 0,
    fromFoundation: 0,
    ...more,
  });
  const own: Partial<FoundationWave> = { name: "Jalur yayasan", ownPupils: true };
  const plans: FoundationWave[][] = [
    [
      wave("demo-central-1", {
        ...own,
        status: "closed",
        seats: 20,
        counts: counts({ accepted: 15, enrolled: 3, withdrawn: 1 }),
        fromFoundation: 19,
      }),
      wave("demo-central-2", {
        counts: counts({ registered: 14, ready: 9, offered: 12, accepted: 8 }),
        waitingOnline: 5,
        fromFoundation: 2,
      }),
    ],
    [
      wave("demo-central-3", {
        gradeLevel: "Kelas 7",
        seats: 96,
        counts: counts({ registered: 11, ready: 4, accepted: 6 }),
        waitingOnline: 2,
        fromFoundation: 9,
      }),
    ],
    [wave("demo-central-4", { gradeLevel: "Kelas 10", opensOn: day(9), endsOn: day(60) })],
    [],
  ];
  return schools().map(({ id, name }, at) => ({ unitId: id, name, waves: plans[at] ?? [] }));
}

const page = (): PublicCentralPage => {
  const [first, second] = schools();
  const open = waves(second!.id).map(({ schoolId: _, schoolName: __, ownPupils: ___, ...w }) => w);
  return {
    name: "Yayasan Bina Contoh",
    schools: [
      { name: first!.name, address: "sekolah-satu", waves: open.slice(1) },
      { name: second!.name, address: "sekolah-dua", waves: [] },
    ],
  };
};

export const demoCentralHandlers = [
  http.get(`${path}/onward-waves`, ({ request }) =>
    HttpResponse.json({ items: waves(unitOf(request)) }),
  ),
  http.get(`${path}/onward-applications`, ({ request }) =>
    HttpResponse.json({ items: sentBy(unitOf(request)) }),
  ),
  http.get(`${path}/onward-checks`, ({ request }) => {
    const { searchParams } = new URL(request.url);
    const items = searchParams.getAll("studentId").map((studentId): OnwardResult => {
      const gap = gapOf(unitOf(request), searchParams.get("intakeId") ?? "", studentId);
      return gap ? { studentId, gap } : { studentId };
    });
    return HttpResponse.json({ items });
  }),
  http.post(`${path}/onward-applications`, async ({ request }) =>
    HttpResponse.json(
      { items: send(unitOf(request), (await request.json()) as OnwardClass) },
      { status: 201 },
    ),
  ),
  http.get(`${path}/foundation/admissions`, () => HttpResponse.json({ schools: overview() })),
  http.get(`${path}/shared-forms`, () => HttpResponse.json({ items: [] })),
  http.get(`${path}/central-pages/:address`, () => HttpResponse.json(page())),
];
