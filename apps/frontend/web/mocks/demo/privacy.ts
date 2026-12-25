import type {
  ConsentDecision,
  ConsentDecisionCreate,
  ConsentPurpose,
  DataSubjectRequest,
  DataSubjectRequestCreate,
  PrivacyNotice,
} from "@cendekia/api-client/privacy";
import { http, HttpResponse } from "msw";

import { directory } from "./students";

const base = "*/api/v1/privacy";
const hour = 3_600_000;
const answerHours = 72;

const notice: PrivacyNotice = {
  id: "demo-notice-2",
  foundationId: "demo-foundation",
  title: "Pemberitahuan privasi untuk wali murid",
  version: 2,
  effectiveFrom: "2026-07-13",
  publishedAt: "2026-07-06T02:00:00Z",
  body: [
    "Sekolah menyimpan nama, tanggal lahir, kelas, kehadiran, nilai, dan tabungan murid untuk menyelenggarakan pendidikan.",
    "Data dibuka hanya oleh petugas yang membutuhkannya. Setiap pembukaan data pribadi dicatat.",
    "Wali dapat meminta untuk melihat, memperbaiki, atau menghapus data anaknya di kantor tata usaha. Sekolah menjawab paling lambat 3 hari.",
    "Penggunaan data di luar kegiatan belajar, seperti foto untuk brosur, hanya dilakukan setelah wali menyetujuinya. Persetujuan dapat dicabut kapan saja.",
  ].join("\n\n"),
};
const purposes: ConsentPurpose[] = [
  {
    id: "demo-purpose-photo",
    code: "school_photo",
    title: "Foto kegiatan di brosur dan media sosial sekolah",
    description: "Foto anak saat kegiatan sekolah dipakai di brosur dan akun resmi sekolah.",
    active: true,
  },
  {
    id: "demo-purpose-email",
    code: "guardian_email",
    title: "Kabar sekolah lewat email",
    description: "Sekolah mengirim kabar kegiatan dan pengumuman ke email wali.",
    active: true,
  },
];

const received = (
  id: string,
  hoursAgo: number,
  row: Pick<DataSubjectRequest, "type" | "subjectType" | "subjectId" | "requesterRelation"> &
    Partial<DataSubjectRequest>,
): DataSubjectRequest => {
  const at = Date.now() - hoursAgo * hour;
  return {
    id,
    identityCheck: "identity_card_seen",
    status: "received",
    version: 1,
    receivedAt: new Date(at).toISOString(),
    dueAt: new Date(at + answerHours * hour).toISOString(),
    ...row,
  };
};
/** The unit's requests, about people who exist in its demo directory. */
const lists = new Map<string, DataSubjectRequest[]>();
function requestsOf(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let rows = lists.get(unit);
  if (!rows) {
    const students = directory(request);
    rows = seed((index) => students[index % students.length]?.id ?? "");
    lists.set(unit, rows);
  }
  return rows;
}
const seed = (student: (index: number) => string): DataSubjectRequest[] => [
  received("demo-request-1", 74.5, {
    type: "correction",
    subjectType: "student",
    subjectId: student(0),
    requesterRelation: "guardian_of_student",
    status: "in_progress",
    description: "Tanggal lahir di rapor berbeda dengan akta kelahiran.",
  }),
  received("demo-request-2", 66.5, {
    type: "access",
    subjectType: "guardian",
    subjectId: "demo-guardian-mother",
    requesterRelation: "self",
  }),
  received("demo-request-3", 3, {
    type: "deletion",
    subjectType: "student",
    subjectId: student(1),
    requesterRelation: "guardian_of_student",
  }),
  received("demo-request-4", 300, {
    type: "access",
    subjectType: "student",
    subjectId: student(2),
    requesterRelation: "guardian_of_student",
    status: "completed",
    outcome: "Salinan data diserahkan kepada wali di kantor tata usaha.",
    closedAt: new Date(Date.now() - 250 * hour).toISOString(),
  }),
];
const decisions: ConsentDecision[] = [];

const missing = () =>
  HttpResponse.json(
    {
      type: "https://cendekia.app/problems/not-found",
      title: "Data tidak ditemukan",
      status: 404,
    },
    { status: 404 },
  );

export const demoPrivacyHandlers = [
  http.get(`${base}/notices/current`, ({ request }) =>
    request.headers.get("Accept")?.includes("application/pdf")
      ? new HttpResponse(new Blob(["%PDF-1.4"], { type: "application/pdf" }), {
          headers: { "Content-Type": "application/pdf" },
        })
      : HttpResponse.json(notice),
  ),
  http.get(`${base}/consent-purposes`, () => HttpResponse.json({ items: purposes })),
  http.get(`${base}/consent-decisions`, ({ request }) => {
    const student = new URL(request.url).searchParams.get("studentId");
    const seen = new Set<string>();
    const items = decisions
      .filter((row) => row.studentId === student)
      .toReversed()
      .filter((row) => {
        const pair = row.guardianId + row.purposeId;
        return !seen.has(pair) && seen.add(pair);
      });
    return HttpResponse.json({ items });
  }),
  http.post(`${base}/consent-decisions`, async ({ request }) => {
    const row: ConsentDecision = {
      ...((await request.json()) as ConsentDecisionCreate),
      id: crypto.randomUUID(),
      recordedAt: new Date().toISOString(),
    };
    decisions.push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.get(`${base}/data-subject-requests`, ({ request }) => {
    const status = new URL(request.url).searchParams.get("status");
    return HttpResponse.json({
      items: requestsOf(request)
        .filter((row) => !status || row.status === status)
        .toSorted((a, b) => Date.parse(a.dueAt) - Date.parse(b.dueAt)),
    });
  }),
  http.post(`${base}/data-subject-requests`, async ({ request }) => {
    const body = (await request.json()) as DataSubjectRequestCreate;
    const row: DataSubjectRequest = {
      ...body,
      id: crypto.randomUUID(),
      status: "received",
      version: 1,
      dueAt: new Date(Date.parse(body.receivedAt) + answerHours * hour).toISOString(),
    };
    requestsOf(request).push(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.get(`${base}/data-subject-requests/:id`, ({ request, params }) => {
    const row = requestsOf(request).find(({ id }) => id === params.id);
    return row ? HttpResponse.json(row) : missing();
  }),
  http.post(`${base}/data-subject-requests/:id/:step`, async ({ request, params }) => {
    const row = requestsOf(request).find(({ id }) => id === params.id);
    const status = ({ start: "in_progress", complete: "completed", refuse: "refused" } as const)[
      String(params.step) as "start" | "complete" | "refuse"
    ];
    if (!row) return missing();
    row.status = status;
    row.version += 1;
    if (status !== "in_progress") {
      row.outcome = ((await request.json()) as { note: string }).note;
      row.closedAt = new Date().toISOString();
    }
    return HttpResponse.json(row);
  }),
];
