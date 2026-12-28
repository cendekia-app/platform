import type {
  Application,
  ApplicationForm,
  ApplicationRow,
  ApplicationStatus,
  AdmitRequest,
  FormAnswers,
  FormCatalogue,
  Handled,
  Intake,
  IntakePlan,
  NewApplication,
  Selection,
  SelectionPlan,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { http, HttpResponse } from "msw";

import { femaleNames, familyNames, maleNames } from "./names";

// A synthetic intake for mock mode: enough rules for the screens, the server keeps the real ones.
const path = "*/api/v1/admission";
type Wave = Omit<Intake, "counts" | "freeSeats" | "takesApplicants" | "waitingSelection">;
type State = { waves: Wave[]; rows: Application[]; selections: Map<string, Selection> };
const units = new Map<string, State>();

const isoDay = (days: number) => {
  const day = new Date();
  day.setDate(day.getDate() + days);
  return day.toLocaleDateString("sv-SE");
};
const at = (days: number, time: string) => `${isoDay(days)}T${time}:00+07:00`;
const now = () => new Date().toISOString();
const operator = (when: string): Handled => ({ name: "Rina Wulandari", you: false, at: when });
const principal = (when: string): Handled => ({ name: "Budi Santoso", you: false, at: when });
const you = (): Handled => ({ name: "Budi Santoso", you: true, at: now() });

const grades = [
  { id: "demo-grade-1", name: "Kelas 1" },
  { id: "demo-grade-2", name: "Kelas 2" },
  { id: "demo-grade-4", name: "Kelas 4" },
];
const year = { id: "demo-year-next", name: "2027/2028" };

/** A few questions of the real catalogue, enough to try the form of a wave. */
const catalogue: FormCatalogue = {
  parts: [
    {
      key: "child",
      label: "Anak",
      labelEn: "Child",
      sensitive: false,
      needsAgreement: false,
      agreed: false,
      hidden: false,
      answers: [],
      fields: [
        ["nickname", "Nama panggilan", "Preferred name"],
        ["home_language", "Bahasa di rumah", "Home language"],
      ].map(([key = "", label = "", labelEn = ""]) => ({
        key,
        label,
        labelEn,
        kind: "line",
        choices: [],
        min: 0,
        max: 120,
        later: false,
        required: false,
      })),
    },
  ],
  untested: "first",
  presets: [
    {
      key: "primary",
      suggested: true,
      form: {
        asks: [
          { part: "child", field: "nickname" },
          { part: "child", field: "home_language", later: true },
        ],
        questions: [],
        ownPapers: [],
      },
      documents: ["birth_certificate", "family_card"],
      laterDocuments: ["photo"],
      steps: ["observation", "parent_interview"],
      language: "id",
    },
  ],
};

function wave(id: string, name: string, more: Partial<Wave>): Wave {
  return {
    id,
    name,
    schoolYearId: year.id,
    schoolYearName: year.name,
    gradeLevelId: grades[0]!.id,
    gradeLevelName: grades[0]!.name,
    opensOn: isoDay(-24),
    endsOn: isoDay(20),
    seats: 28,
    ownPupils: false,
    order: "registered",
    documents: ["birth_certificate", "family_card", "guardian_identity"],
    status: "open",
    made: operator(at(-30, "09:10")),
    opened: principal(at(-26, "08:20")),
    version: 3,
    ...more,
  };
}

function applicant(
  waveId: string,
  number: number,
  status: ApplicationStatus,
  more: Partial<Application> = {},
): Application {
  const seed = number + waveId.length * 7;
  const female = seed % 2 === 0;
  const given = female ? femaleNames : maleNames;
  const family = familyNames[(seed * 5) % familyNames.length]!;
  const name = `${given[(seed * 7) % given.length]} ${family}`;
  const born = `2021-${String((seed % 9) + 1).padStart(2, "0")}-${String((seed % 27) + 1).padStart(2, "0")}`;
  const mother = `${femaleNames[(seed * 11) % femaleNames.length]} ${family}`;
  const registered = operator(at(-23 + Math.floor(number / 2), "09:35"));
  return {
    id: `${waveId}-${number}`,
    intakeId: waveId,
    number,
    name,
    birthDate: born,
    child: {
      name,
      gender: female ? "female" : "male",
      birthDate: born,
      birthPlace: "Bandung",
      previousSchool: "TK Harapan Contoh",
    },
    guardian: { name: mother, relationship: "mother", phone: `+62812000${1000 + number}` },
    status,
    ready: true,
    documentsSeen: 3,
    seen: ["birth_certificate", "family_card", "guardian_identity"],
    erased: false,
    online: false,
    steps: [],
    agreements: [],
    registeredAt: registered.at,
    consentAt: registered.at,
    registered,
    history:
      status === "registered"
        ? []
        : [{ from: "registered", to: past(status), by: principal(at(-6, "10:05")) }],
    version: 2,
    ...more,
  };
}
const past = (status: ApplicationStatus) => (status === "expired" ? "offered" : status);

function newState(): State {
  const main = "demo-wave-1";
  const score = "demo-wave-3";
  const rows: Application[] = [];
  const add = (
    count: number,
    status: ApplicationStatus,
    more?: (n: number) => Partial<Application>,
  ) => {
    for (let i = 0; i < count; i++) rows.push(applicant(main, rows.length + 1, status, more?.(i)));
  };
  add(9, "enrolled");
  add(4, "accepted");
  add(5, "offered", () => ({ offerUntil: isoDay(4) }));
  add(1, "expired", () => ({ offerUntil: isoDay(-2) }));
  add(1, "withdrawn");
  add(2, "reserve", (n) => ({ reservePlace: n + 1 }));
  add(8, "registered");
  add(3, "registered", (n) => ({
    ready: false,
    seen: n === 2 ? [] : ["birth_certificate"],
    documentsSeen: n === 2 ? 0 : 1,
  }));
  for (const [index, points] of [91.5, 88, 84.25, 84.25, 79].entries())
    rows.push(applicant(score, index + 1, "registered", { score: points }));
  return {
    waves: [
      wave(main, "Gelombang 1", {}),
      wave("demo-wave-2", "Gelombang 2", {
        opensOn: isoDay(28),
        endsOn: isoDay(70),
        seats: 32,
        status: "draft",
        opened: undefined,
        version: 1,
      }),
      wave(score, "Pindahan kelas 4", {
        gradeLevelId: grades[2]!.id,
        gradeLevelName: grades[2]!.name,
        opensOn: isoDay(-40),
        endsOn: isoDay(-3),
        seats: 3,
        order: "score",
      }),
    ],
    rows,
    selections: new Map(),
  };
}

function stateOf(request: Request): State {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const state = units.get(unit) ?? newState();
  units.set(unit, state);
  return state;
}

/** The wave with what its families say now. */
function shown(state: State, row: Wave): Intake {
  const own = state.rows.filter(({ intakeId }) => intakeId === row.id);
  const count = (status: ApplicationStatus) => own.filter((one) => one.status === status).length;
  const counts = {
    registered: count("registered"),
    ready: own.filter((one) => one.status === "registered" && one.ready).length,
    offered: count("offered"),
    reserve: count("reserve"),
    accepted: count("accepted"),
    enrolled: count("enrolled"),
    expired: count("expired"),
    withdrawn: count("withdrawn"),
    declined: count("declined"),
  };
  const today = isoDay(0);
  return {
    ...row,
    counts,
    freeSeats: Math.max(0, row.seats - counts.offered - counts.accepted - counts.enrolled),
    takesApplicants: row.status === "open" && row.opensOn <= today && today <= row.endsOn,
    waitingSelection: state.selections.get(row.id)?.status === "waiting",
  };
}

const problem = (status: number, title: string, slug: string, more: object = {}) =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${slug}`, title, status, ...more },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
const missing = () => problem(404, m.error_unexpected(), "not-found");

type Id = string | readonly string[] | undefined;
function changeWave(state: State, id: Id, next: Partial<Wave> = {}): Intake | undefined {
  const found = state.waves.find((row) => row.id === id);
  if (!found) return undefined;
  const saved = { ...found, ...next, version: found.version + 1 };
  state.waves = state.waves.map((row) => (row.id === id ? saved : row));
  return shown(state, saved);
}
const answer = (body: object | undefined, status = 200) =>
  body ? HttpResponse.json(body, { status }) : missing();

function move(
  state: State,
  id: Id,
  to: Exclude<ApplicationStatus, "expired">,
  more: Partial<Application> = {},
  reason?: string,
) {
  const found = state.rows.find((row) => row.id === id);
  if (!found) return undefined;
  const saved: Application = {
    ...found,
    ...more,
    status: to,
    reservePlace: to === "reserve" ? more.reservePlace : undefined,
    history: [
      ...found.history,
      { from: past(found.status), to, by: you(), ...(reason ? { reason } : {}) },
    ],
    version: found.version + 1,
  };
  state.rows = state.rows.map((row) => (row.id === id ? saved : row));
  return saved;
}

const planOf = (plan: IntakePlan) => ({
  ...plan,
  schoolYearName: year.name,
  gradeLevelName: grades.find(({ id }) => id === plan.gradeLevelId)?.name ?? grades[0]!.name,
});

function written(intake: Wave, form: ApplicationForm) {
  return {
    name: form.child.name,
    birthDate: form.child.birthDate,
    child: form.child,
    guardian: form.guardian,
    seen: form.documentsSeen,
    documentsSeen: form.documentsSeen.length,
    score: form.score,
    ready:
      form.documentsSeen.length === intake.documents.length &&
      (intake.order !== "score" || form.score !== undefined),
  };
}

function propose(state: State, intake: Intake, plan: SelectionPlan) {
  const ready = state.rows.filter(
    (row) => row.intakeId === intake.id && row.status === "registered" && row.ready,
  );
  const rank = (row: ApplicationRow) =>
    intake.order === "score"
      ? -(row.score ?? 0)
      : intake.order === "age"
        ? Date.parse(row.birthDate ?? "")
        : row.number;
  const placed = (row: ApplicationRow) => plan.tieOrder?.indexOf(row.id) ?? 0;
  const ordered = ready.toSorted(
    (a, b) => rank(a) - rank(b) || placed(a) - placed(b) || a.number - b.number,
  );
  const seats = Math.max(0, intake.freeSeats - intake.counts.reserve);
  const last = ordered[seats - 1];
  const next = ordered[seats];
  if (last && next && rank(last) === rank(next) && !plan.tieOrder?.length) {
    const tied = ordered.filter((row) => rank(row) === rank(last));
    return problem(409, "Ada urutan yang sama di batas kursi", "selection-tie", {
      errors: tied.map((row) => ({ location: "body.tieOrder", message: String(row.number) })),
    });
  }
  state.selections.set(intake.id, {
    id: `${intake.id}-selection-${intake.version}`,
    status: "waiting",
    offerUntil: plan.offerUntil,
    proposed: operator(now()),
    reserves: intake.counts.reserve,
    rows: ordered.map((row, index) =>
      Object.assign({}, row, {
        place: index + 1,
        result: index < seats ? ("offered" as const) : ("reserve" as const),
      }),
    ),
    stale: false,
    ...(plan.tieReason ? { tieReason: plan.tieReason } : {}),
    version: 1,
  });
  return answer(changeWave(state, intake.id));
}

function decide(state: State, id: string, approve: boolean, reason?: string) {
  const selection = state.selections.get(id);
  if (!selection) return missing();
  state.selections.set(id, {
    ...selection,
    status: approve ? "approved" : "rejected",
    decided: you(),
    ...(reason ? { reason } : {}),
    version: selection.version + 1,
  });
  let place = state.rows.filter((row) => row.intakeId === id && row.status === "reserve").length;
  if (approve)
    for (const row of selection.rows) {
      if (row.result === "offered")
        move(state, row.id, "offered", { offerUntil: selection.offerUntil });
      else move(state, row.id, "reserve", { reservePlace: ++place });
    }
  return answer(changeWave(state, id));
}

const body = async <T>(request: Request) => (await request.json()) as T;
const one = (value: Id) => (typeof value === "string" ? value : "");

export const demoAdmissionHandlers = [
  http.get(`${path}/intakes`, ({ request }) => {
    const state = stateOf(request);
    return HttpResponse.json({ items: state.waves.map((row) => shown(state, row)) });
  }),
  http.get(`${path}/form-catalogue`, () => HttpResponse.json(catalogue)),
  http.get(`${path}/applications/:id/answers`, () =>
    HttpResponse.json({ sections: [], missing: [], version: 1 } satisfies FormAnswers),
  ),
  http.post(`${path}/intakes`, async ({ request }) => {
    const state = stateOf(request);
    const made = wave(`demo-wave-${state.waves.length + 1}`, "", {
      ...planOf(await body<IntakePlan>(request)),
      status: "draft",
      made: you(),
      opened: undefined,
      version: 1,
    });
    state.waves = [made, ...state.waves];
    return HttpResponse.json(shown(state, made), { status: 201 });
  }),
  http.get(`${path}/intakes/:id`, ({ request, params }) => {
    const state = stateOf(request);
    const found = state.waves.find((row) => row.id === params.id);
    return answer(found && shown(state, found));
  }),
  http.patch(`${path}/intakes/:id`, async ({ request, params }) =>
    answer(changeWave(stateOf(request), params.id, planOf(await body<IntakePlan>(request)))),
  ),
  http.post(`${path}/intakes/:id/open`, ({ request, params }) =>
    answer(changeWave(stateOf(request), params.id, { status: "open", opened: you() })),
  ),
  http.post(`${path}/intakes/:id/close`, ({ request, params }) =>
    answer(changeWave(stateOf(request), params.id, { status: "closed", closed: you() })),
  ),
  http.get(`${path}/intakes/:id/applications`, ({ request, params }) => {
    const query = new URL(request.url).searchParams;
    const status = query.getAll("status").flatMap((value) => value.split(","));
    const q = (query.get("q") ?? "").toLowerCase();
    const after = Number(query.get("cursor") ?? 0);
    const limit = Number(query.get("limit") ?? 50);
    const rows = stateOf(request)
      .rows.filter((row) => row.intakeId === params.id && row.number > after)
      .filter((row) => !status.length || status.includes(row.status))
      .filter((row) => row.name.toLowerCase().includes(q) || String(row.number) === q);
    const items = rows.slice(0, limit);
    return HttpResponse.json({
      items,
      ...(rows.length > limit ? { nextCursor: String(items.at(-1)?.number) } : {}),
    });
  }),
  http.post(`${path}/intakes/:id/applications`, async ({ request, params }) => {
    const state = stateOf(request);
    const found = state.waves.find((row) => row.id === params.id);
    if (!found) return missing();
    const form = await body<NewApplication>(request);
    const own = state.rows.filter((row) => row.intakeId === found.id);
    if (own.some((row) => row.name === form.child.name && row.birthDate === form.child.birthDate))
      return problem(
        409,
        "Anak ini sudah terdaftar untuk tahun ajaran ini",
        "application-duplicate",
      );
    const row = applicant(found.id, own.length + 1, "registered", {
      ...written(found, form),
      registeredAt: now(),
      consentAt: now(),
      registered: you(),
      version: 1,
    });
    state.rows = [...state.rows, row];
    return HttpResponse.json(row, { status: 201 });
  }),
  http.get(`${path}/applications/:id`, ({ request, params }) =>
    answer(stateOf(request).rows.find((row) => row.id === params.id)),
  ),
  http.patch(`${path}/applications/:id`, async ({ request, params }) => {
    const state = stateOf(request);
    const row = state.rows.find(({ id }) => id === params.id);
    const found = state.waves.find(({ id }) => id === row?.intakeId);
    if (!row || !found) return missing();
    const form = await body<ApplicationForm>(request);
    const saved = { ...row, ...written(found, form), version: row.version + 1 };
    state.rows = state.rows.map((other) => (other.id === row.id ? saved : other));
    return HttpResponse.json(saved);
  }),
  http.post(`${path}/applications/:id/accept`, ({ request, params }) =>
    answer(move(stateOf(request), params.id, "accepted")),
  ),
  http.post(`${path}/applications/:id/withdraw`, async ({ request, params }) => {
    const { reason } = await body<{ reason: string }>(request);
    return answer(move(stateOf(request), params.id, "withdrawn", {}, reason));
  }),
  http.post(`${path}/applications/:id/decline`, async ({ request, params }) => {
    const { reason } = await body<{ reason: string }>(request);
    return answer(move(stateOf(request), params.id, "declined", {}, reason));
  }),
  http.get(`${path}/intakes/:id/selection`, ({ request, params }) =>
    answer(stateOf(request).selections.get(one(params.id))),
  ),
  http.post(`${path}/intakes/:id/selection`, async ({ request, params }) => {
    const state = stateOf(request);
    const found = state.waves.find((row) => row.id === params.id);
    return found
      ? propose(state, shown(state, found), await body<SelectionPlan>(request))
      : missing();
  }),
  http.post(`${path}/intakes/:id/selection/approve`, ({ request, params }) =>
    decide(stateOf(request), one(params.id), true),
  ),
  http.post(`${path}/intakes/:id/selection/reject`, async ({ request, params }) =>
    decide(
      stateOf(request),
      one(params.id),
      false,
      (await body<{ reason: string }>(request)).reason,
    ),
  ),
  http.post(`${path}/intakes/:id/offers`, async ({ request, params }) => {
    const state = stateOf(request);
    const first = state.rows
      .filter((row) => row.intakeId === params.id && row.status === "reserve")
      .toSorted((a, b) => (a.reservePlace ?? 0) - (b.reservePlace ?? 0))[0];
    if (!first) return problem(409, "Tidak ada cadangan yang menunggu", "no-reserve");
    const application = move(state, first.id, "offered", {
      offerUntil: (await body<{ offerUntil: string }>(request)).offerUntil,
    });
    return HttpResponse.json({ application, intake: changeWave(state, params.id) });
  }),
  http.post(`${path}/intakes/:id/enrolments`, async ({ request, params }) => {
    const state = stateOf(request);
    const { applicationIds, confirmedIds = [] } = await body<AdmitRequest>(request);
    const rows = applicationIds.map((applicationId, index) => {
      const number = state.rows.find(({ id }) => id === applicationId)?.number ?? 0;
      // The first one looks like a pupil the school already has, so the screen has to ask.
      if (index === 0 && applicationIds.length > 1 && !confirmedIds.includes(applicationId))
        return {
          applicationId,
          number,
          problem: "possible-duplicate",
          message: "Sudah ada murid dengan nama dan tanggal lahir yang sama",
        };
      const studentId = `${applicationId}-student`;
      move(state, applicationId, "enrolled", { studentId });
      return { applicationId, number, studentId };
    });
    return HttpResponse.json({ intake: changeWave(state, params.id), rows });
  }),
];
