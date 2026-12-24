import type {
  DocumentHead,
  Graduate,
  Graduation,
  GraduationList,
  IncomingLetterList,
  Letter,
  LetterList,
  PupilGraduation,
  ReportAverages,
} from "@cendekia/api-client/administration";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";

// Synthetic letters and a graduation to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/administration";
const head: DocumentHead = {
  school: "SD Contoh Cendekia",
  number: "20200001",
  address: "Jalan Contoh 1, Bandung, Jawa Barat",
  contact: "Telepon 022 0000000, sd@contoh.sch.id",
  place: "Bandung",
  principal: "Sri Wahyuni, S.Pd.",
  principalId: "NIY 2010.07.001",
};
const className = "4A";
const pupils = demoClassPupils()
  .filter(({ classGroupId }) => classGroupId === "demo-class-4a")
  .map(({ studentId: id, name, nis }, index) => ({
    id,
    name,
    nis,
    nisn: `00${String(12_340_000 + index)}`,
    birthPlace: "Bandung",
    bornOn: "2014-08-17",
    className,
  }));

const plain = { kind: "letter", attachment: "", reason: "", head, version: 1 } as const;
const letters: Letter[] = [
  {
    ...plain,
    id: "demo-letter-1",
    subject: "Undangan rapat orang tua",
    addressee: "Orang tua atau wali murid kelas 4A\ndi tempat",
    body: "Dengan hormat,\n\nKami mengundang Bapak/Ibu untuk membahas persiapan asesmen akhir semester.\n\nAtas perhatian Bapak/Ibu, kami ucapkan terima kasih.",
    state: "submitted",
  },
  {
    ...plain,
    id: "demo-letter-2",
    kind: "certificate",
    subject: "Surat Keterangan Murid Aktif",
    addressee: "",
    body: "adalah benar murid yang terdaftar dan aktif belajar di sekolah kami.\n\nSurat keterangan ini dibuat untuk digunakan sebagaimana mestinya.",
    state: "issued",
    number: "014/XII/2026",
    issuedOn: "2026-12-14",
    ...(pupils[0] ? { pupil: pupils[0], studentId: pupils[0].id } : {}),
  },
  {
    ...plain,
    id: "demo-letter-3",
    subject: "Izin kegiatan luar sekolah",
    addressee: "Kepala Dinas Pendidikan Kota Bandung",
    body: "Dengan hormat,\n\nKami memberitahukan kegiatan kunjungan museum untuk murid kelas 4.",
    state: "draft",
    reason: "Tanggal kegiatan belum ditulis",
  },
];

const incoming: IncomingLetterList = {
  items: [
    {
      id: "demo-incoming-1",
      number: "0032/2026",
      receivedOn: "2026-12-11",
      writtenOn: "2026-12-09",
      letterNumber: "421/118-Disdik",
      sender: "Dinas Pendidikan Kota Bandung",
      summary: "Undangan sosialisasi asesmen, 12 Januari 2027",
      addressee: "Wakil kepala kurikulum",
      note: "",
      version: 1,
    },
  ],
};

const subjects = ["Pendidikan Agama", "Bahasa Indonesia", "Matematika", "IPAS"];
const marks = [8250, 8600, 7975, 8425];
const graduates = pupils.map((pupil, index): Graduate => ({
  pupil,
  marks: marks.map((mark) => ({ hundredths: mark + (index % 5) * 100 })),
  average: 8313 + (index % 5) * 100,
  missing: index ? [] : ["decision"],
  ...(index ? { graduated: true } : {}),
}));
const graduation: Graduation = {
  id: "demo-graduation",
  schoolYear: "2026/2027",
  decidedOn: "2027-06-07",
  classIds: ["demo-class-4a"],
  subjects,
  state: "draft",
  reason: "",
  revision: 0,
  complete: false,
  head,
  pupils: graduates,
  version: 1,
};

const missing = () =>
  HttpResponse.json(
    { type: "https://cendekia.app/problems/not-found", title: "Data tidak ada", status: 404 },
    { status: 404 },
  );

export const demoAdministrationHandlers = [
  http.get(`${base}/letters`, ({ request }) => {
    const state = new URL(request.url).searchParams.get("state");
    return HttpResponse.json({
      items: letters
        .filter((one) => !state || one.state === state)
        .map(({ body: _, head: __, pupil, studentId: ___, attachment: ____, ...line }) => ({
          ...line,
          ...(pupil ? { studentName: pupil.name } : {}),
        })),
    } satisfies LetterList);
  }),
  http.get(`${base}/letters/:id`, ({ params }) => {
    const found = letters.find(({ id }) => id === params.id);
    return found ? HttpResponse.json(found) : missing();
  }),
  http.get(`${base}/incoming-letters`, () => HttpResponse.json(incoming)),
  http.get(`${base}/graduations`, () =>
    HttpResponse.json({
      items: [
        {
          id: graduation.id,
          schoolYear: graduation.schoolYear,
          decidedOn: graduation.decidedOn,
          state: graduation.state,
          revision: 0,
          pupils: graduates.length,
          graduated: graduates.length - 1,
        },
      ],
    } satisfies GraduationList),
  ),
  http.get(`${base}/graduations/:id`, () => HttpResponse.json(graduation)),
  http.get(`${base}/graduations/:id/report-averages`, () =>
    HttpResponse.json({
      subjects,
      pupils: graduates.map(({ pupil, marks: own }) => ({ studentId: pupil.id, marks: own })),
    } satisfies ReportAverages),
  ),
  http.get(`${base}/pupils/:id/graduation`, () => HttpResponse.json({} satisfies PupilGraduation)),
];
