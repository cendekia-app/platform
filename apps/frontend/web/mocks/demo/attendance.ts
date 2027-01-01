import type {
  Class,
  Correction,
  CorrectionRequest,
  Decision,
  FoundationMonth,
  Mark,
  MonthlyReport,
  Proposal,
  Pupil,
  Register,
  RegisterPreview,
  SemesterRecap,
  Submission,
} from "@cendekia/api-client/attendance";
import { http, HttpResponse } from "msw";

import { familyNames, femaleNames, maleNames } from "./names";
import { createRandom } from "./random";
import { accessOf, activeDemoPersona } from "./shell";

const base = "*/api/v1/attendance";
const classes = [
  { id: "demo-class-4a", name: "4A", pupils: 28 },
  { id: "demo-class-4b", name: "4B", pupils: 27 },
  { id: "demo-class-5a", name: "5A", pupils: 26 },
].map(({ id, name, pupils }) => ({ id, name, pupils: roll(id, pupils) }));

function roll(id: string, count: number): Pupil[] {
  const random = createRandom(24).fork(id);
  return Array.from({ length: count }, (_, i) => ({
    id: `${id}-${i + 1}`,
    name: `${random.pick(i % 2 ? maleNames : femaleNames)} ${random.pick(familyNames)}`,
  })).toSorted((a, b) => a.name.localeCompare(b.name, "id"));
}
/** Most pupils are present; the few exceptions differ per class and day. */
function typical(pupils: readonly Pupil[], seed: string): Mark[] {
  const random = createRandom(7).fork(seed);
  return pupils.map(({ id }) => {
    const chance = random.next();
    const status =
      chance < 0.92 ? "hadir" : chance < 0.96 ? "sakit" : chance < 0.985 ? "izin" : "alpa";
    return { studentId: id, status, late: status === "hadir" && random.next() < 0.04 };
  });
}

const jakarta = (date: Date) =>
  new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(date);
const shift = (day: string, days: number) =>
  new Date(Date.parse(`${day}T00:00:00Z`) + days * 86_400_000).toISOString().slice(0, 10);
const isSchoolDay = (day: string) => new Date(`${day}T00:00:00Z`).getUTCDay() !== 0;
/** The third school day after `day`, the launch default for corrections. */
function deadline(day: string) {
  let left = 3;
  let at = day;
  while (left > 0) {
    at = shift(at, 1);
    if (isSchoolDay(at)) left -= 1;
  }
  return at;
}

const registers = new Map<string, Register>();
/** Earlier days are complete. Today every class but the teacher's own has been sent. */
function registerOf(unit: string, group: (typeof classes)[number], day: string) {
  const key = `${unit}:${group.id}:${day}`;
  const today = jakarta(new Date());
  if (!registers.has(key) && isSchoolDay(day) && (day < today || group.name !== "4A"))
    registers.set(key, {
      id: key,
      version: 1,
      marks: typical(group.pupils, key),
      submittedAt: `${day}T00:1${group.name === "4B" ? 2 : 6}:00Z`,
      correctThrough: deadline(day),
    });
  return registers.get(key);
}
const count = (marks: readonly Mark[], status: Mark["status"]) =>
  marks.filter((mark) => mark.status === status).length;

const refuse = (status: number, code: string, title: string) =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${code}`, title, status },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
const unitOf = (request: Request) => request.headers.get("X-Unit-ID") ?? "";
const find = (id: unknown) => classes.find((group) => group.id === id);

type Pending = { item: CorrectionRequest; maker: ReturnType<typeof activeDemoPersona> };
const queues = new Map<string, Map<string, Pending>>();
function queue(unit: string) {
  const existing = queues.get(unit);
  if (existing) return existing;
  const group = classes[0]!;
  let day = shift(jakarta(new Date()), -7);
  if (!isSchoolDay(day)) day = shift(day, -1);
  const register = registerOf(unit, group, day)!;
  const item: CorrectionRequest = {
    id: crypto.randomUUID(),
    registerId: register.id,
    classGroupId: group.id,
    classGroupName: group.name,
    day,
    baseVersion: register.version,
    kind: "amend",
    reason: "guardian_confirmation",
    status: "pending",
    version: 1,
    createdAt: `${day}T06:00:00Z`,
    makerName: "Rina",
    yearClosed: false,
    mine: false,
    marks: typical(group.pupils, "request"),
  };
  const pending = new Map<string, Pending>([[item.id, { item, maker: "homeroom_teacher" }]]);
  queues.set(unit, pending);
  return pending;
}

function waiting(unit: string) {
  const reader = activeDemoPersona();
  const grant = accessOf(unit, reader).permissions.find(
    ({ key }) => key === "attendance.correction_request.read",
  );
  const visible: CorrectionRequest[] = [];
  if (!grant) return visible;
  for (const { item, maker } of queue(unit).values()) {
    const mine = maker === reader;
    if (
      grant.relation === "all" ||
      (grant.relation === "own" && mine && find(item.classGroupId)?.name === "4A")
    )
      visible.push({ ...item, mine });
  }
  return visible;
}

const replies = new Map<string, { signature: string; item: CorrectionRequest }>();
function writeRequest(
  request: Request,
  body: Proposal | Decision,
  write: () => CorrectionRequest | Response,
) {
  const token = request.headers.get("Idempotency-Key");
  if (!token) return refuse(400, "invalid-request", "Kunci wajib diisi");
  const key = JSON.stringify([unitOf(request), activeDemoPersona(), token]);
  const signature = JSON.stringify([request.url, request.headers.get("If-Match"), body]);
  const previous = replies.get(key);
  if (previous && previous.signature !== signature)
    return refuse(409, "idempotency-key-reused", "Kunci sudah digunakan");
  const item = previous?.item ?? write();
  if (item instanceof Response) return item;
  replies.set(key, { signature, item });
  return HttpResponse.json(item, { status: "decision" in body ? 200 : 201 });
}

export const demoAttendanceHandlers = [
  http.get(`${base}/semester-recaps`, ({ request }) => {
    const query = new URL(request.url).searchParams;
    const group = find(query.get("classGroupId"));
    if (!group) return refuse(404, "attendance-class-unknown", "Rombel tidak ditemukan");
    const today = jakarta(new Date());
    const body: SemesterRecap = {
      semesterId: query.get("semesterId") ?? "",
      classGroupId: group.id,
      classGroupName: group.name,
      schoolYear: "2026/2027",
      semesterNumber: 1,
      from: shift(today, -60),
      through: today,
      items: group.pupils.map(({ id, name }, i) => {
        const missing = i % 9 === 4 ? 2 : 0;
        const sakit = i % 5 === 0 ? 2 : 0;
        const izin = i % 7 === 0 ? 1 : 0;
        const alpa = i % 11 === 3 ? 1 : 0;
        return {
          studentId: id,
          name,
          complete: !missing,
          expected: 50,
          recorded: 50 - missing,
          hadir: 50 - missing - sakit - izin - alpa,
          sakit,
          izin,
          alpa,
          late: 0,
          missing,
          held: 0,
        };
      }),
    };
    return HttpResponse.json(body);
  }),
  http.get(`${base}/semester-recaps/classes`, () => {
    const own = activeDemoPersona() === "homeroom_teacher";
    return HttpResponse.json({
      items: classes
        .filter(({ name }) => !own || name === "4A")
        .map(({ id, name }) => ({ id, name })),
    });
  }),
  http.get(`${base}/held-registers`, () =>
    HttpResponse.json({ items: [], more: false, yearClosed: false }),
  ),
  http.get(`${base}/correction-requests`, ({ request }) =>
    HttpResponse.json({ items: waiting(unitOf(request)) }),
  ),
  http.post<{ id: string }, Proposal>(
    `${base}/registers/:id/correction-requests`,
    async ({ request, params }) => {
      const body = await request.json();
      return writeRequest(request, body, () => {
        const unit = unitOf(request);
        const group = find(body.classGroupId);
        const maker = activeDemoPersona();
        const grant = accessOf(unit, maker).permissions.find(
          ({ key }) => key === "attendance.correction_request.create",
        );
        if (!grant || (grant.relation === "own" && group?.name !== "4A"))
          return refuse(403, "forbidden", "Tidak dapat mengajukan koreksi");
        const register = group && registerOf(unit, group, body.day);
        if (!group || !register || register.id !== params.id)
          return refuse(404, "attendance-class-unknown", "Rombel tidak ditemukan");
        if (request.headers.get("If-Match") !== `"${register.version}"`)
          return refuse(412, "version-conflict", "Presensi sudah dikoreksi orang lain");
        if ([...queue(unit).values()].some(({ item }) => item.registerId === register.id))
          return refuse(409, "attendance-request-pending", "Pengajuan masih menunggu");
        if (body.kind !== "amend" || !body.marks)
          return refuse(409, "attendance-not-held", "Presensi tidak tertahan");
        if (jakarta(new Date()) <= register.correctThrough)
          return refuse(409, "attendance-window-open", "Masa koreksi belum berakhir");
        const item: CorrectionRequest = {
          id: crypto.randomUUID(),
          registerId: register.id,
          baseVersion: register.version,
          classGroupId: group.id,
          classGroupName: group.name,
          day: body.day,
          kind: body.kind,
          reason: body.reason,
          marks: body.marks,
          status: "pending",
          version: 1,
          createdAt: new Date().toISOString(),
          mine: true,
          yearClosed: false,
          makerName: maker === "homeroom_teacher" ? "Rina" : "Hana Prameswari",
        };
        queue(unit).set(item.id, { item, maker });
        return item;
      });
    },
  ),
  http.post<{ id: string }, Decision>(
    `${base}/correction-requests/:id/decide`,
    async ({ request, params }) => {
      const body = await request.json();
      return writeRequest(request, body, () => {
        const unit = unitOf(request);
        const current = waiting(unit).find(({ id }) => id === params.id);
        if (!current)
          return refuse(409, "attendance-request-decided", "Pengajuan sudah diputuskan");
        if (
          current.mine ||
          !accessOf(unit, activeDemoPersona()).permissions.some(
            ({ key }) => key === "attendance.correction_request.decide",
          )
        )
          return refuse(403, "forbidden", "Tidak dapat memutuskan pengajuan");
        if (request.headers.get("If-Match") !== `"${current.version}"`)
          return refuse(412, "version-conflict", "Pengajuan sudah berubah");
        const status = body.decision === "approve" ? "approved" : "rejected";
        if (status === "approved") {
          const register = registers.get(current.registerId);
          if (!register || register.version !== current.baseVersion || !current.marks)
            return refuse(409, "attendance-basis-conflict", "Presensi sudah berubah");
          registers.set(register.id, {
            ...register,
            version: register.version + 1,
            marks: current.marks,
          });
        }
        queue(unit).delete(current.id);
        return { ...current, status, version: current.version + 1 };
      });
    },
  ),
  http.get("*/api/v1/attendance/foundation/monthly-reports", ({ request }) => {
    const from = `${new URL(request.url).searchParams.get("month")}-01`;
    const next = `${shift(from, 31).slice(0, 7)}-01`;
    const body: FoundationMonth = {
      from,
      through: shift(next, -1),
      releasedOn: shift(next, 6),
      items: [
        {
          unitId: "demo-unit-sd",
          unitName: "SD Demo",
          coverage: "released",
          expected: 3650,
          recorded: 3590,
          missing: 60,
          held: 0,
        },
        { unitId: "demo-unit-smp", unitName: "SMP Demo", coverage: "suppressed" },
        { unitId: "demo-unit-tk", unitName: "TK Demo", coverage: "off" },
      ],
    };
    return HttpResponse.json(body);
  }),
  http.get(`${base}/classes`, ({ request }) => {
    const today = jakarta(new Date());
    const day = new URL(request.url).searchParams.get("day") ?? today;
    const own = activeDemoPersona() === "homeroom_teacher";
    const items = classes
      .filter(({ name }) => !own || name === "4A")
      .map((group): Class => {
        const r = registerOf(unitOf(request), group, day);
        return {
          id: group.id,
          name: group.name,
          register: r && {
            submittedAt: r.submittedAt,
            corrected: r.version > 1,
            hadir: count(r.marks, "hadir"),
            sakit: count(r.marks, "sakit"),
            izin: count(r.marks, "izin"),
            alpa: count(r.marks, "alpa"),
            late: r.marks.filter(({ late }) => late).length,
          },
        };
      });
    return HttpResponse.json({ items, today, calendar: isSchoolDay(day) ? "open" : "closed" });
  }),
  http.get(`${base}/class-groups/:id/register-preview`, ({ request, params }) => {
    const group = find(params.id);
    if (!group) return refuse(404, "attendance-class-unknown", "Rombel tidak ditemukan");
    const today = jakarta(new Date());
    const day = new URL(request.url).searchParams.get("day") ?? today;
    const accepted = registerOf(unitOf(request), group, day);
    const until = accepted?.correctThrough ?? deadline(day);
    const body: RegisterPreview = {
      semesterId: "demo-term",
      basis: "0".repeat(64),
      eligible: isSchoolDay(day),
      stale: false,
      voided: false,
      departed: [],
      editable: isSchoolDay(day) && today <= until,
      routineThrough: until,
      pupils: group.pupils,
      accepted,
      pending: waiting(unitOf(request)).find((item) => item.registerId === accepted?.id),
    };
    return HttpResponse.json(body);
  }),
  http.post<never, Submission>(`${base}/registers`, async ({ request }) => {
    const body = await request.json();
    const key = `${unitOf(request)}:${body.classGroupId}:${body.day}`;
    if (registers.has(key))
      return refuse(409, "attendance-register-exists", "Presensi rombel sudah tercatat");
    const register = {
      id: key,
      version: 1,
      marks: body.marks,
      submittedAt: new Date().toISOString(),
      correctThrough: deadline(jakarta(new Date())),
    };
    registers.set(key, register);
    return HttpResponse.json(register, { status: 201 });
  }),
  http.post<{ id: string }, Correction>(
    `${base}/registers/:id/corrections`,
    async ({ request, params }) => {
      const body = await request.json();
      const current = registers.get(params.id);
      if (!current) return refuse(404, "attendance-class-unknown", "Rombel tidak ditemukan");
      if (request.headers.get("If-Match") !== `"${current.version}"`)
        return refuse(412, "attendance-version-conflict", "Presensi sudah dikoreksi orang lain");
      const next = {
        ...current,
        version: current.version + 1,
        marks: body.marks,
        submittedAt: new Date().toISOString(),
      };
      registers.set(params.id, next);
      return HttpResponse.json(next, { status: 201 });
    },
  ),
  http.get(`${base}/monthly-reports`, ({ request }) => {
    const query = new URL(request.url).searchParams;
    const group = find(query.get("classGroupId"));
    if (!group) return refuse(404, "attendance-class-unknown", "Rombel tidak ditemukan");
    const today = jakarta(new Date());
    const from = `${query.get("month")}-01`;
    const end = shift(`${shift(from, 31).slice(0, 7)}-01`, -1);
    const report: MonthlyReport = {
      from,
      through: end > today ? today : end,
      expected: 0,
      recorded: 0,
      hadir: 0,
      sakit: 0,
      izin: 0,
      alpa: 0,
      late: 0,
      missing: 0,
      held: 0,
    };
    for (let day = from; day <= report.through; day = shift(day, 1)) {
      if (!isSchoolDay(day)) continue;
      report.expected += group.pupils.length;
      const marks = registerOf(unitOf(request), group, day)?.marks;
      if (!marks) {
        report.missing += group.pupils.length;
        continue;
      }
      report.recorded += marks.length;
      for (const mark of marks) {
        report[mark.status] += 1;
        if (mark.late) report.late += 1;
      }
    }
    return HttpResponse.json(report);
  }),
];
