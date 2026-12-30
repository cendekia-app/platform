import type {
  ClassTeaching,
  NewSubject,
  Subject,
  TeachingPost,
} from "@cendekia/api-client/academic";
import type {
  CardContent,
  ClassReport,
  Gradebook,
  GradebookLine,
  GradebookPlan,
  GradebookPupil,
  ReportCard,
  ReportEntry,
  ReportPupil,
  Rubric,
  RubricForm,
  RubricUpdate,
  ScoreChanges,
} from "@cendekia/api-client/grading";
import { http, HttpResponse } from "msw";

import { finalScore, isComplete } from "~/features/grading/model/scores";
import { rubricMost, rubricScore } from "~/lib/rubric";

import { familyNames, femaleNames, maleNames } from "./names";

// Synthetic subjects, scores and reports for mock mode: enough rules for the screens, the server keeps the real ones.
const semester = "demo-term-1";
const year = "demo-year";
const classes = [
  { id: "demo-class-4a", name: "4A", grade: "Kelas 4", pupils: 8 },
  { id: "demo-class-4b", name: "4B", grade: "Kelas 4", pupils: 6 },
  { id: "demo-class-5a", name: "5A", grade: "Kelas 5", pupils: 6 },
];
const national: [string, string, Subject["category"], Subject["reporting"]?][] = [
  ["PAI", "Pendidikan Agama Islam dan Budi Pekerti", "religion"],
  ["PPKN", "Pendidikan Pancasila", "general"],
  ["BINDO", "Bahasa Indonesia", "general"],
  ["MTK", "Matematika", "general"],
  ["IPAS", "Ilmu Pengetahuan Alam dan Sosial", "general"],
  ["PJOK", "Pendidikan Jasmani, Olahraga, dan Kesehatan", "general"],
  ["SENI", "Seni Rupa", "general", "narrative"],
  ["BING", "Bahasa Inggris", "general"],
];
const topics = [
  ["Tugas pecahan", "membandingkan dan mengurutkan pecahan"],
  ["Tugas luas", "menghitung luas persegi dan segitiga"],
  ["Ujian akhir semester", "materi satu semester"],
] as const;

type Book = Omit<Gradebook, "complete" | "pupils" | "assessments">;
type State = {
  subjects: Subject[];
  teaching: ClassTeaching[];
  books: Book[];
  reports: Omit<ClassReport, "books" | "subjects" | "subjectsHandedIn">[];
  cards: ReportCard[];
  rubrics: Rubric[];
};
const units = new Map<string, State>();

/** The pupils of the demo classes, as the class list and the cards name them. */
export const demoClassPupils = () =>
  classes.flatMap(({ id }, i) =>
    pupilsOf(i).map((pupil) => Object.assign({ classGroupId: id }, pupil)),
  );

const nameOf = (at: number) =>
  `${(at % 2 ? femaleNames : maleNames)[(at * 7) % femaleNames.length] ?? "Bintang"} ${familyNames[(at * 5) % familyNames.length] ?? "Contoh"}`;
const pupilsOf = (index: number) =>
  Array.from({ length: classes[index]?.pupils ?? 0 }, (_, i) => ({
    studentId: `demo-grading-${index}-${i}`,
    name: nameOf(index * 11 + i + 3),
    nis: `24${index}${String(i + 1).padStart(2, "0")}`,
  })).toSorted((a, b) => a.name.localeCompare(b.name, "id"));

function describe(book: Book, pupil: GradebookPupil): GradebookPupil {
  const best = pupil.scores
    .filter((s) => !s.excused && s.score !== undefined)
    .toSorted((a, b) => (b.score ?? 0) - (a.score ?? 0))[0];
  const topic = book.plan.find(({ id }) => id === best?.assessmentId)?.topic;
  const final = finalScore(book, pupil);
  const { finalScore: _, ...rest } = pupil;
  return {
    ...rest,
    ...(final === undefined ? {} : { finalScore: final }),
    complete: isComplete(book, pupil),
    composedDescription: topic ? `Menunjukkan penguasaan yang baik dalam ${topic}.` : "",
  };
}

function seed(): State {
  const subjects = national.map(([code, name, category, reporting], i): Subject => ({
    id: `demo-subject-${code.toLowerCase()}`,
    code,
    name,
    category,
    reporting: reporting ?? "score",
    position: i + 1,
    archived: false,
    version: 1,
  }));
  const teaching = classes.map((c, index): ClassTeaching => ({
    classGroupId: c.id,
    classGroupName: c.name,
    gradeLevelName: c.grade,
    version: index === 2 ? 0 : 1,
    items:
      index === 2
        ? []
        : subjects.map((s, i) => ({
            id: `demo-teaching-${c.name}-${s.code}`.toLowerCase(),
            subjectId: s.id,
            subjectName: s.name,
            staffId: i % 3 ? "demo-rina" : "demo-dedi",
            staffName: i % 3 ? "Rina Lestari" : "Dedi Kurniawan",
          })),
  }));
  const books = teaching.flatMap((row, index) =>
    row.items.map((post, i) => {
      const subject = subjects[i];
      const words = subject?.reporting === "narrative";
      const maths = subject?.code === "MTK";
      const plan =
        words || (index === 1 && maths)
          ? []
          : topics.map(([title, topic], n) => ({
              id: `${post.id}-${n}`,
              title,
              topic,
              kind: n === 2 ? ("semester" as const) : ("topic" as const),
              weight: n + 1,
              sourced: false,
            }));
      const book: Book = {
        teachingId: post.id,
        semesterId: semester,
        classGroupId: row.classGroupId,
        classGroupName: row.classGroupName,
        subjectName: post.subjectName,
        reporting: subject?.reporting ?? "score",
        staffId: post.staffId,
        staffName: post.staffId === "demo-rina" ? "Rina" : "Dedi",
        status: maths || index > 0 ? "open" : "submitted",
        reportStatus: "draft",
        returnReason: "",
        mine: maths,
        canReturn: true,
        method: "average",
        passing: 75,
        plan,
        items: [],
        version: 1,
      };
      book.items = pupilsOf(index).map((p, n) => {
        const waiting = maths && n > 4;
        const pupil = Object.assign({}, p, {
          complete: false,
          composedDescription: "",
          description: words ? "Berani mencoba warna baru dan bercerita tentang gambarnya." : "",
          scores: plan.flatMap((a, k) => {
            if (waiting && k > 0) return [];
            const score = 64 + ((n * 13 + k * 7 + i * 5) % 34);
            const remedial = score < 70 ? { remedial: 76 } : {};
            return [Object.assign({ assessmentId: a.id, excused: false, score }, remedial)];
          }),
        });
        return describe(book, pupil);
      });
      return book;
    }),
  );
  const reports = classes.map((c, index) =>
    Object.assign(index < 2 ? { homeroomName: index ? "Dedi" : "Rina" } : {}, {
      classGroupId: c.id,
      classGroupName: c.name,
      gradeLevelName: c.grade,
      semesterId: semester,
      status: "draft" as const,
      returnReason: "",
      mine: index === 0,
      diniyah: false,
      version: 1,
      items: pupilsOf(index).map((p, n): ReportPupil =>
        Object.assign({}, p, n < 2 ? { sick: n, excused: 1, unexcused: 0 } : {}, {
          note: n < 2 ? "Rajin membaca dan suka membantu teman." : "",
          cocurricular: "",
          activities: n === 0 ? [{ name: "Pramuka", remark: "Aktif mengikuti latihan." }] : [],
          register: { sick: n % 3, excused: n % 2, unexcused: 0 },
        }),
      ),
    }),
  );
  return { subjects, teaching, books, reports, cards: [], rubrics: [sampleRubric()] };
}

function sampleRubric(): Rubric {
  const levels = [
    { name: "Perlu bimbingan", description: "", points: 20 },
    { name: "Cukup", description: "", points: 35 },
    { name: "Sangat baik", description: "", points: 50 },
  ];
  const criteria = ["Ketepatan", "Penjelasan"].map((name) => ({ name, levels }));
  return {
    id: "demo-rubric-1",
    title: "Proyek matematika",
    criteria,
    most: rubricMost(criteria),
    retired: false,
    mine: true,
    authorName: "Rina Lestari",
    version: 1,
  };
}

function open(request: Request): State {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const state = units.get(unit) ?? seed();
  units.set(unit, state);
  return state;
}

const problem = (code: string, title: string, status = 409) =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${code}`, title, status },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
const missing = () => problem("not-found", "Data tidak ditemukan", 404);

const full = (book: Book): Gradebook => ({
  ...book,
  assessments: book.plan.length,
  pupils: book.items.length,
  complete: book.items.filter((p) => p.complete).length,
});
const line = (book: Book): GradebookLine => {
  const {
    items: _items,
    plan: _plan,
    method: _method,
    passing: _passing,
    canReturn: _return,
    reportStatus: _report,
    ...rest
  } = full(book);
  return rest;
};
const booksOf = (state: State, classGroup: string) =>
  state.books.filter((b) => b.classGroupId === classGroup);
const reportOf = (state: State, id: unknown): ClassReport | undefined => {
  const report = state.reports.find((r) => r.classGroupId === id);
  if (!report) return undefined;
  const books = booksOf(state, report.classGroupId).map(line);
  return {
    ...report,
    books,
    subjects: books.length,
    subjectsHandedIn: books.filter((b) => b.status === "submitted").length,
  };
};

function cardOf(state: State, report: ClassReport, pupil: ReportPupil): ReportCard {
  const content: CardContent = {
    schoolName: "SD Contoh Cendekia",
    schoolNumber: "20000001",
    address: "Jalan Contoh 1, Bandung",
    name: pupil.name,
    nis: pupil.nis,
    nisn: `00${pupil.nis}00001`.slice(0, 10),
    className: report.classGroupName,
    phase: report.gradeLevelName === "Kelas 5" ? "C" : "B",
    schoolYear: "2026/2027",
    semester: 1,
    subjects: booksOf(state, report.classGroupId).flatMap((book) => {
      const row = book.items.find(({ studentId }) => studentId === pupil.studentId);
      return row
        ? [
            {
              name: book.subjectName,
              category: "general" as const,
              reporting: book.reporting,
              description: row.description || row.composedDescription,
              ...(row.finalScore === undefined ? {} : { score: row.finalScore }),
            },
          ]
        : [];
    }),
    cocurricular: pupil.cocurricular,
    activities: pupil.activities,
    sick: pupil.sick ?? 0,
    excused: pupil.excused ?? 0,
    unexcused: pupil.unexcused ?? 0,
    note: pupil.note,
    homeroom: report.homeroomName ?? "",
    principal: "Budi Santoso",
    principalId: "NIP. 197001011995121001",
    place: "Sukamaju",
    ...(pupil.height === undefined ? {} : { height: pupil.height }),
    ...(pupil.weight === undefined ? {} : { weight: pupil.weight }),
  };
  return {
    studentId: pupil.studentId,
    classGroupId: report.classGroupId,
    semesterId: report.semesterId,
    revision: 0,
    content,
  };
}

const academic = "*/api/v1/academic";
const grading = "*/api/v1/grading";
const bookPath = `${grading}/gradebooks/:teaching/:semester`;
const classPath = `${grading}/class-reports/:classGroup/:semester`;

const onBook = (
  path: string,
  method: "put" | "patch" | "post",
  change: (
    book: Book,
    body: unknown,
    state: State,
    params: Record<string, unknown>,
  ) => Response | undefined,
) =>
  http[method](bookPath + path, async ({ request, params }) => {
    const state = open(request);
    const book = state.books.find(({ teachingId }) => teachingId === params.teaching);
    if (!book) return missing();
    const text = await request.text();
    const refusal = change(book, text ? JSON.parse(text) : undefined, state, params);
    if (refusal) return refusal;
    book.version += 1;
    book.items = book.items.map((pupil) => describe(book, pupil));
    return HttpResponse.json(full(book));
  });

const onReport = (
  path: string,
  method: "patch" | "post",
  change: (report: State["reports"][number], body: unknown, state: State) => void,
) =>
  http[method](classPath + path, async ({ request, params }) => {
    const state = open(request);
    const report = state.reports.find(({ classGroupId }) => classGroupId === params.classGroup);
    if (!report) return missing();
    const text = await request.text();
    change(report, text ? JSON.parse(text) : undefined, state);
    report.version += 1;
    for (const book of booksOf(state, report.classGroupId)) book.reportStatus = report.status;
    return HttpResponse.json(reportOf(state, report.classGroupId));
  });

/** Who teaches what in the demo classes. */
export const demoTeaching = (request: Request): readonly ClassTeaching[] => open(request).teaching;

export const demoGradingHandlers = [
  http.get(`${academic}/subjects`, ({ request }) =>
    HttpResponse.json({ items: open(request).subjects }),
  ),
  http.post(`${academic}/subjects/preset`, ({ request }) =>
    HttpResponse.json({ items: open(request).subjects }),
  ),
  http.post(`${academic}/subjects`, async ({ request }) => {
    const { subjects } = open(request);
    const body = (await request.json()) as NewSubject;
    const code = body.code.toUpperCase();
    if (subjects.some((s) => s.code === code || s.name === body.name))
      return problem("subject-taken", "Mata pelajaran ini sudah ada");
    const subject: Subject = {
      ...body,
      code,
      id: crypto.randomUUID(),
      archived: false,
      version: 1,
    };
    subjects.push(subject);
    subjects.sort((a, b) => a.position - b.position);
    return HttpResponse.json(subject, { status: 201 });
  }),
  http.patch(`${academic}/subjects/:id`, async ({ request, params }) => {
    const subject = open(request).subjects.find(({ id }) => id === params.id);
    if (!subject) return missing();
    Object.assign(subject, await request.json(), { version: subject.version + 1 });
    return HttpResponse.json(subject);
  }),
  http.get(`${academic}/teaching`, ({ request }) =>
    HttpResponse.json({
      schoolYearId: new URL(request.url).searchParams.get("schoolYearId") ?? year,
      items: open(request).teaching,
    }),
  ),
  http.put(`${academic}/classes/:id/teaching`, async ({ request, params }) => {
    const state = open(request);
    const row = state.teaching.find(({ classGroupId }) => classGroupId === params.id);
    if (!row) return missing();
    const body = (await request.json()) as { items: TeachingPost[] };
    row.version += 1;
    row.items = body.items.map((post) =>
      Object.assign({}, post, {
        id: `demo-teaching-${row.classGroupName}-${post.subjectId}`,
        subjectName: state.subjects.find(({ id }) => id === post.subjectId)?.name ?? "",
      }),
    );
    return HttpResponse.json(row);
  }),

  http.get(`${grading}/gradebooks`, ({ request }) => {
    const classGroup = new URL(request.url).searchParams.get("classGroupId");
    return HttpResponse.json({
      items: open(request)
        .books.filter((b) => (classGroup ? b.classGroupId === classGroup : b.mine))
        .map(line),
    });
  }),
  http.get(bookPath, ({ request, params }) => {
    const book = open(request).books.find(({ teachingId }) => teachingId === params.teaching);
    return book ? HttpResponse.json(full(book)) : missing();
  }),
  onBook("/plan", "put", (book, body) => {
    const plan = body as GradebookPlan;
    book.method = plan.method;
    book.passing = plan.passing;
    const before = new Map(book.plan.map((a) => [a.id, a.rubric]));
    book.plan = plan.assessments.map((a) =>
      Object.assign({}, a, {
        id: a.id ?? crypto.randomUUID(),
        sourced: false,
        rubric: before.get(a.id ?? ""),
      }),
    );
    return undefined;
  }),
  onBook("/scores", "patch", (book, body) => {
    const { scores, descriptions } = body as ScoreChanges;
    for (const change of scores) {
      const { studentId, assessmentId, levels, remedial, excused = false } = change;
      const pupil = book.items.find((p) => p.studentId === studentId);
      if (!pupil) continue;
      const rubric = book.plan.find(({ id }) => id === assessmentId)?.rubric;
      const score = levels && rubric ? rubricScore(rubric, levels) : change.score;
      pupil.scores = pupil.scores.filter((s) => s.assessmentId !== assessmentId);
      if (score !== undefined || excused)
        pupil.scores.push({
          assessmentId,
          excused,
          ...(score === undefined ? {} : { score }),
          ...(remedial === undefined ? {} : { remedial }),
          ...(levels ? { levels } : {}),
        });
    }
    for (const { studentId, description } of descriptions) {
      const pupil = book.items.find((p) => p.studentId === studentId);
      if (pupil) pupil.description = description;
    }
    return undefined;
  }),
  onBook("/submit", "post", (book) => {
    if (book.items.some((p) => !p.complete))
      return problem("gradebook-incomplete", "Nilai belum lengkap", 422);
    book.status = "submitted";
    book.returnReason = "";
    return undefined;
  }),
  onBook("/return", "post", (book, body) => {
    book.status = "open";
    book.returnReason = (body as { reason: string }).reason;
    return undefined;
  }),

  http.get(`${grading}/rubrics`, ({ request }) =>
    HttpResponse.json({ items: open(request).rubrics }),
  ),
  http.post(`${grading}/rubrics`, async ({ request }) => {
    const body = (await request.json()) as RubricForm;
    const rubric: Rubric = {
      ...body,
      id: crypto.randomUUID(),
      most: rubricMost(body.criteria),
      retired: false,
      mine: true,
      authorName: "Rina Lestari",
      version: 1,
    };
    open(request).rubrics.unshift(rubric);
    return HttpResponse.json(rubric, { status: 201 });
  }),
  http.patch(`${grading}/rubrics/:id`, async ({ request, params }) => {
    const rubric = open(request).rubrics.find(({ id }) => id === params.id);
    if (!rubric) return missing();
    const body = (await request.json()) as RubricUpdate;
    Object.assign(rubric, body, { most: rubricMost(body.criteria), version: rubric.version + 1 });
    return HttpResponse.json(rubric);
  }),
  onBook("/assessments/:assessment/rubric", "put", (book, body, state, params) => {
    const column = book.plan.find(({ id }) => id === params.assessment);
    if (!column) return missing();
    if (book.items.some((p) => p.scores.some((s) => s.assessmentId === column.id)))
      return problem("rubric-scored", "Sudah ada skor, rubrik tidak bisa diganti");
    const { rubricId } = body as { rubricId?: string };
    column.rubric = state.rubrics.find(({ id }) => id === rubricId)?.criteria;
    return undefined;
  }),

  http.get(`${grading}/class-reports`, ({ request }) => {
    const state = open(request);
    return HttpResponse.json({
      items: state.reports.map((r) => {
        const { items: _, books: __, mine: ___, ...rest } = reportOf(state, r.classGroupId)!;
        return rest;
      }),
    });
  }),
  http.get(`${classPath}/cards`, ({ request, params }) => {
    const state = open(request);
    const report = reportOf(state, params.classGroup);
    if (!report) return missing();
    const issued = state.cards.filter((c) => c.classGroupId === report.classGroupId);
    return HttpResponse.json({
      items:
        report.status === "published"
          ? issued
          : report.items.map((pupil) => cardOf(state, report, pupil)),
    });
  }),
  // The demo pupils of the student page are not in these classes, so each of them shows the first pupil's card.
  http.get(`${grading}/report-cards`, ({ request }) => {
    const state = open(request);
    const report = reportOf(state, classes[0]?.id)!;
    const [pupil] = report.items;
    if (!pupil) return HttpResponse.json({ items: [] });
    const latest = { ...cardOf(state, report, pupil), revision: 1, issuedOn: "2026-12-19" };
    const earlier = {
      ...latest,
      semesterId: "demo-term-0",
      issuedOn: "2026-06-20",
      content: { ...latest.content, semester: 2, schoolYear: "2025/2026", className: "3A" },
    };
    return HttpResponse.json({ items: [latest, earlier] });
  }),
  http.get(classPath, ({ request, params }) => {
    const report = reportOf(open(request), params.classGroup);
    return report ? HttpResponse.json(report) : missing();
  }),
  onReport("", "patch", (report, body) => {
    for (const entry of (body as { items: ReportEntry[] }).items) {
      const index = report.items.findIndex(({ studentId }) => studentId === entry.studentId);
      const pupil = report.items[index];
      if (!pupil) continue;
      const { name, nis, register } = pupil;
      report.items[index] = { ...entry, name, nis, ...(register ? { register } : {}) };
    }
  }),
  onReport("/submit", "post", (report) => {
    report.status = "submitted";
    report.returnReason = "";
  }),
  onReport("/publish", "post", (report, _, state) => {
    report.status = "published";
    const whole = reportOf(state, report.classGroupId)!;
    state.cards = [
      ...state.cards.filter((c) => c.classGroupId !== report.classGroupId),
      ...whole.items.map((pupil) =>
        Object.assign(cardOf(state, whole, pupil), {
          revision: 1,
          issuedOn: new Date().toLocaleDateString("sv-SE"),
        }),
      ),
    ];
  }),
  onReport("/return", "post", (report, body) => {
    report.status = "draft";
    report.returnReason = (body as { reason: string }).reason;
  }),
];
