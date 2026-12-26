import { formatRupiah } from "@cendekia/i18n";
import type { ReactNode } from "react";

import { terbilang } from "~/components/print/terbilang";

import {
  DEFAULT_DOC_CONTEXT,
  formatNumber,
  tanggal,
  type DocCategory,
  type DocContextData,
  type DocLayout,
  type DocStudent,
  type Values,
} from "./model";
import {
  Copies,
  DocTable,
  DocTitle,
  Facts,
  LetterHead,
  Letterhead,
  Lines,
  Para,
  Signatures,
  type Orientation,
  type Signer,
} from "./paper";

type FieldKind = "text" | "textarea" | "date" | "select" | "money" | "student" | "staff" | "class";

export type Field = {
  key: string;
  label: string;
  kind: FieldKind;
  hint?: string;
  placeholder?: string;
  options?: string[];
  group?: string;
};

export type RenderContext = {
  number: string;
  layout: DocLayout;
  verified: boolean;
  code: string;
  data: DocContextData;
};

export type DocTemplate = {
  id: string;
  name: string;
  category: DocCategory;
  description: string;
  series: { format: string; code: string; base: number };
  orientation?: Orientation;
  approval: boolean;
  bulk?: boolean;
  fields: Field[];
  defaults: (data?: DocContextData) => Values;
  title: (v: Values, data?: DocContextData) => string;
  body: (v: Values, ctx: RenderContext) => ReactNode;
  signers: (v: Values, data?: DocContextData) => Signer[];
};

const principalSigner = (data: DocContextData): Signer => ({
  role: "Kepala Sekolah,",
  name: data.school.principal.name,
  id: data.school.principal.id,
});

const treasurerSigner = (data: DocContextData): Signer => ({
  role: "Bendahara,",
  name: data.school.treasurer.name,
  id: data.school.treasurer.id,
});

const blank = (label: string) => <span className="doc-muted">[{label}]</span>;
const val = (v: Values, key: string, label: string) => (v[key]?.trim() ? v[key] : blank(label));

const firstStudent = (data: DocContextData) =>
  data.students.find((s) => !s.archived && (!s.status || s.status === "Aktif"));

const studentOf = (
  id?: string,
  data: DocContextData = DEFAULT_DOC_CONTEXT,
): DocStudent | undefined => (id ? data.students.find((s) => s.id === id) : undefined);

const staffOf = (id: string | undefined, data: DocContextData) =>
  id ? data.staff.find((p) => p.id === id) : undefined;

const birth = (s?: DocStudent) =>
  s ? [s.birthPlace, tanggal(s.birthDate)].filter(Boolean).join(", ") : "";

const studentRows = (s: DocStudent | undefined): [string, ReactNode][] => [
  ["Nama", s ? <strong key="n">{s.name}</strong> : blank("Nama murid")],
  ["Tempat, tanggal lahir", birth(s) || blank("Tempat, tanggal lahir")],
  ["NIS / NISN", s ? `${s.nis} / ${s.nisn || "-"}` : blank("NIS / NISN")],
  ["Kelas", s?.className || blank("Kelas")],
  ["Nama orang tua/wali", s?.guardian || blank("Orang tua/wali")],
];

const dateText = (v: Values, fallbackIso: string, key = "date") => tanggal(v[key] || fallbackIso);

const moneyVal = (v: Values, key: string) => Number((v[key] ?? "").replace(/\D/g, "")) || 0;

/** The series with dots where the sequence goes, for the sheet while the document is still a draft. */
export const draftNumber = (
  format: string,
  code: string,
  data: DocContextData = DEFAULT_DOC_CONTEXT,
) =>
  formatNumber(
    format.replace(/\{urut(:\d)?\}/g, "...."),
    0,
    code,
    data.todayIso,
    data.school.short,
  );

const LETTER = (code: string, base: number) => ({
  format: "{kode}/{urut:3}/{unit}/{bulan}/{tahun}",
  code,
  base,
});

const activeLetter: DocTemplate = {
  id: "active-letter",
  name: "Surat keterangan aktif",
  category: "Kesiswaan",
  description:
    "Menerangkan murid masih aktif belajar, untuk BPJS, beasiswa, atau tunjangan orang tua.",
  series: LETTER("422", 118),
  approval: true,
  bulk: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    {
      key: "purpose",
      label: "Keperluan",
      kind: "text",
      placeholder: "Persyaratan pendaftaran beasiswa",
    },
    { key: "date", label: "Tanggal surat", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    purpose: "Persyaratan administrasi",
    date: data.todayIso,
  }),
  title: () => "Surat keterangan aktif",
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    return (
      <>
        <DocTitle title="Surat Keterangan Aktif Belajar" number={ctx.number} />
        <Para>
          Yang bertanda tangan di bawah ini, Kepala {ctx.data.school.name}, menerangkan bahwa:
        </Para>
        <Facts rows={studentRows(s)} />
        <Para>
          adalah benar murid {ctx.data.school.name} yang terdaftar dan masih aktif mengikuti
          kegiatan belajar pada Tahun Pelajaran 2026/2027.
        </Para>
        <Para>
          Surat keterangan ini dibuat untuk keperluan{" "}
          <strong>{val(v, "purpose", "Keperluan")}</strong> dan dapat dipergunakan sebagaimana
          mestinya.
        </Para>
      </>
    );
  },
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [principalSigner(data)],
};

const invitation: DocTemplate = {
  id: "invitation",
  name: "Undangan rapat",
  category: "Surat",
  description:
    "Undangan rapat komite, rapat wali murid, atau rapat dewan guru, dengan hari, tempat, dan acara.",
  series: LETTER("005", 41),
  approval: true,
  fields: [
    { key: "to", label: "Kepada", kind: "text", group: "Surat" },
    { key: "subject", label: "Perihal", kind: "text", group: "Surat" },
    { key: "attach", label: "Lampiran", kind: "text", group: "Surat", placeholder: "-" },
    { key: "date", label: "Hari dan tanggal rapat", kind: "date", group: "Rapat" },
    {
      key: "time",
      label: "Waktu",
      kind: "text",
      group: "Rapat",
      placeholder: "09.00 WIB s.d. selesai",
    },
    { key: "place", label: "Tempat", kind: "text", group: "Rapat" },
    {
      key: "agenda",
      label: "Acara",
      kind: "textarea",
      group: "Rapat",
      hint: "Satu acara per baris.",
    },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    to: "Bapak/Ibu Orang Tua/Wali Murid",
    subject: "Undangan rapat",
    attach: "-",
    date: data.todayIso,
    time: "09.00 WIB s.d. selesai",
    place: "Aula sekolah",
    agenda: "Pembukaan\nPenyampaian program sekolah\nTanya jawab",
  }),
  title: (v) => v.subject || "Undangan rapat",
  body: (v, ctx) => (
    <>
      <LetterHead
        number={ctx.number}
        attach={v.attach}
        subject={v.subject || "Undangan"}
        date={dateText(v, ctx.data.todayIso)}
        city={ctx.data.school.city}
      />
      <p className="mb-4">
        Kepada Yth.
        <br />
        <strong>{val(v, "to", "Penerima")}</strong>
        <br />
        di tempat
      </p>
      <p className="mb-3">
        <em>Assalamu&apos;alaikum warahmatullahi wabarakatuh.</em>
      </p>
      <Para>
        Dengan hormat, kami mengundang Bapak/Ibu untuk menghadiri rapat yang akan dilaksanakan pada:
      </Para>
      <Facts
        rows={[
          ["Hari, tanggal", v.date ? tanggal(v.date, true) : blank("Tanggal")],
          ["Waktu", val(v, "time", "Waktu")],
          ["Tempat", val(v, "place", "Tempat")],
        ]}
      />
      <Para indent={false}>Dengan acara:</Para>
      <Lines text={v.agenda ?? ""} />
      <Para>
        Mengingat pentingnya acara tersebut, kami mengharapkan kehadiran Bapak/Ibu tepat pada
        waktunya. Atas perhatian dan kehadirannya kami ucapkan terima kasih.
      </Para>
      <p>
        <em>Wassalamu&apos;alaikum warahmatullahi wabarakatuh.</em>
      </p>
    </>
  ),
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [principalSigner(data)],
};

const assignment: DocTemplate = {
  id: "assignment",
  name: "Surat tugas",
  category: "Surat",
  description: "Menugaskan guru atau tendik untuk pelatihan, lomba, atau kegiatan di luar sekolah.",
  series: LETTER("094", 63),
  approval: true,
  fields: [
    { key: "staff", label: "Pegawai yang ditugaskan", kind: "staff" },
    {
      key: "task",
      label: "Tugas",
      kind: "textarea",
      placeholder: "Mengikuti pelatihan Kurikulum Merdeka tingkat kota",
    },
    { key: "place", label: "Tempat", kind: "text" },
    { key: "start", label: "Mulai", kind: "date" },
    { key: "end", label: "Sampai", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    staff: data.staff.find((p) => p.kind === "Guru" && !p.archived)?.id ?? data.staff[0]?.id ?? "",
    task: "Mengikuti kegiatan pembinaan guru tingkat kota",
    place: `Dinas Pendidikan Kota ${data.school.city}`,
    start: data.todayIso,
    end: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Surat tugas ${staffOf(v.staff, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => {
    const p = staffOf(v.staff, ctx.data);
    const when =
      v.start && v.end && v.start !== v.end
        ? `${tanggal(v.start, true)} s.d. ${tanggal(v.end, true)}`
        : v.start
          ? tanggal(v.start, true)
          : "";
    return (
      <>
        <DocTitle title="Surat Tugas" number={ctx.number} />
        <Para>
          Yang bertanda tangan di bawah ini, Kepala {ctx.data.school.name}, menugaskan kepada:
        </Para>
        <Facts
          rows={[
            ["Nama", p ? <strong key="n">{p.name}</strong> : blank("Nama pegawai")],
            ["NIP / NUPTK", p ? p.nip || p.nuptk || "-" : blank("NIP / NUPTK")],
            ["Jabatan", p?.position || blank("Jabatan")],
            ["Unit kerja", ctx.data.school.name],
          ]}
        />
        <Para indent={false}>Untuk:</Para>
        <Para>{val(v, "task", "Tugas")}</Para>
        <Facts
          rows={[
            ["Hari, tanggal", when || blank("Tanggal")],
            ["Tempat", val(v, "place", "Tempat")],
          ]}
        />
        <Para>
          Demikian surat tugas ini dibuat untuk dilaksanakan dengan penuh tanggung jawab, dan
          melaporkan hasilnya setelah tugas selesai.
        </Para>
      </>
    );
  },
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [principalSigner(data)],
};

const notice: DocTemplate = {
  id: "notice",
  name: "Surat pemberitahuan wali murid",
  category: "Surat",
  description:
    "Pemberitahuan untuk orang tua per murid: libur, kegiatan, atau panggilan, dicetak satu per murid sekelas.",
  series: LETTER("421", 207),
  approval: true,
  bulk: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    { key: "subject", label: "Perihal", kind: "text" },
    {
      key: "message",
      label: "Isi pemberitahuan",
      kind: "textarea",
      hint: "Kalimat pembuka dan penutup sudah tersedia.",
    },
    { key: "date", label: "Tanggal surat", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    subject: "Pemberitahuan kegiatan sekolah",
    message:
      "Kegiatan belajar mengajar diliburkan pada hari Jumat karena sekolah digunakan untuk kegiatan asesmen. Murid kembali belajar seperti biasa pada hari Senin.",
    date: data.todayIso,
  }),
  title: (v) => v.subject || "Surat pemberitahuan",
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    return (
      <>
        <LetterHead
          number={ctx.number}
          subject={v.subject || "Pemberitahuan"}
          date={dateText(v, ctx.data.todayIso)}
          city={ctx.data.school.city}
        />
        <p className="mb-4">
          Kepada Yth.
          <br />
          Bapak/Ibu {s?.guardian || blank("Orang tua/wali")}
          <br />
          Orang tua/wali dari <strong>{s?.name || blank("Nama murid")}</strong> (
          {s?.className || blank("Kelas")})
          <br />
          di tempat
        </p>
        <Para>Dengan hormat, bersama surat ini kami sampaikan pemberitahuan sebagai berikut.</Para>
        <Para>{val(v, "message", "Isi pemberitahuan")}</Para>
        <Para>
          Demikian pemberitahuan ini kami sampaikan. Atas perhatian dan kerja sama Bapak/Ibu kami
          ucapkan terima kasih.
        </Para>
      </>
    );
  },
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [principalSigner(data)],
};

const recommendation: DocTemplate = {
  id: "recommendation",
  name: "Surat rekomendasi",
  category: "Kesiswaan",
  description: "Rekomendasi murid untuk beasiswa, lomba, atau melanjutkan ke jenjang berikutnya.",
  series: LETTER("423", 22),
  approval: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    { key: "purpose", label: "Direkomendasikan untuk", kind: "text" },
    {
      key: "reason",
      label: "Alasan",
      kind: "textarea",
      hint: "Prestasi, sikap, atau keikutsertaan yang mendukung.",
    },
    { key: "date", label: "Tanggal surat", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    purpose: "Program beasiswa prestasi",
    reason:
      "Selama belajar di sekolah ini, murid tersebut menunjukkan prestasi akademik yang baik, berperilaku santun, dan aktif dalam kegiatan sekolah.",
    date: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Rekomendasi ${studentOf(v.student, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => (
    <>
      <DocTitle title="Surat Rekomendasi" number={ctx.number} />
      <Para>
        Yang bertanda tangan di bawah ini, Kepala {ctx.data.school.name}, memberikan rekomendasi
        kepada:
      </Para>
      <Facts rows={studentRows(studentOf(v.student, ctx.data)).slice(0, 4)} />
      <Para>{val(v, "reason", "Alasan")}</Para>
      <Para>
        Atas dasar tersebut, kami merekomendasikan murid tersebut untuk{" "}
        <strong>{val(v, "purpose", "Keperluan")}</strong>. Demikian surat rekomendasi ini dibuat
        untuk dipergunakan sebagaimana mestinya.
      </Para>
    </>
  ),
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [principalSigner(data)],
};

const skHomeroom: DocTemplate = {
  id: "sk-homeroom",
  name: "SK wali kelas",
  category: "SK",
  description:
    "Keputusan kepala sekolah tentang wali kelas, dengan lampiran rombel dan wali dari Data induk.",
  series: LETTER("800", 15),
  approval: true,
  fields: [
    {
      key: "year",
      label: "Tahun pelajaran",
      kind: "select",
      options: ["2026/2027", "2027/2028"],
    },
    { key: "date", label: "Ditetapkan tanggal", kind: "date" },
    {
      key: "considering",
      label: "Menimbang (tambahan)",
      kind: "textarea",
      hint: "Kosongkan bila cukup dengan pertimbangan baku.",
    },
    {
      key: "basis",
      label: "Mengingat (tambahan)",
      kind: "textarea",
      hint: "Satu dasar hukum per baris.",
    },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    year: "2026/2027",
    date: data.todayIso,
    considering: "",
    basis: "",
  }),
  title: (v) => `SK wali kelas ${v.year ?? ""}`.trim(),
  body: (v, ctx) => {
    const rows = ctx.data.rombels
      .filter((r) => !r.archived)
      .toSorted((a, b) => a.name.localeCompare(b.name, "id", { numeric: true }));
    const considering = [
      "bahwa untuk kelancaran pembinaan murid dan administrasi kelas perlu ditetapkan wali kelas;",
      "bahwa nama-nama yang tercantum dalam lampiran keputusan ini dipandang cakap dan mampu melaksanakan tugas sebagai wali kelas;",
      ...(v.considering ?? "")
        .split("\n")
        .map((l) => l.trim())
        .filter(Boolean),
    ];
    const basis = [
      "Undang-Undang Nomor 20 Tahun 2003 tentang Sistem Pendidikan Nasional;",
      "Peraturan Pemerintah Nomor 57 Tahun 2021 tentang Standar Nasional Pendidikan;",
      ...(v.basis ?? "")
        .split("\n")
        .map((l) => l.trim())
        .filter(Boolean),
    ];
    return (
      <>
        <DocTitle
          title={`Keputusan Kepala ${ctx.data.school.name}`}
          number={ctx.number}
          sub={
            <>
              <span className="block font-bold">TENTANG</span>
              <span className="block font-bold uppercase">
                Penetapan Wali Kelas Tahun Pelajaran {v.year}
              </span>
            </>
          }
        />
        <Facts
          tight
          className="mb-3"
          rows={[
            [
              "Menimbang",
              <ol key="m" className="doc-list-alpha pl-5">
                {considering.map((c, i) => (
                  // oxlint-disable-next-line react/no-array-index-key -- user-entered lines may match
                  <li key={`${i}-${c}`}>{c}</li>
                ))}
              </ol>,
            ],
            [
              "Mengingat",
              <ol key="g" className="list-decimal pl-5">
                {basis.map((c, i) => (
                  // oxlint-disable-next-line react/no-array-index-key -- user-entered lines may match
                  <li key={`${i}-${c}`}>{c}</li>
                ))}
              </ol>,
            ],
          ]}
        />
        <p className="mb-2 text-center font-bold">MEMUTUSKAN</p>
        <Facts
          tight
          rows={[
            ["Menetapkan", ""],
            [
              "Pertama",
              `Menetapkan nama-nama sebagaimana tercantum dalam lampiran sebagai wali kelas ${ctx.data.school.name} Tahun Pelajaran ${v.year}.`,
            ],
            [
              "Kedua",
              "Wali kelas bertugas membina murid, mengelola administrasi kelas, dan menjadi penghubung sekolah dengan orang tua.",
            ],
            [
              "Ketiga",
              "Keputusan ini berlaku sejak tanggal ditetapkan dengan ketentuan akan diperbaiki apabila terdapat kekeliruan.",
            ],
          ]}
        />
        <Signatures
          signers={[principalSigner(ctx.data)]}
          date={dateText(v, ctx.data.todayIso)}
          place={ctx.data.school.city}
          verified={ctx.verified}
          code={ctx.code}
        />
        <div className="break-before-page pt-6">
          <p className="doc-text-small">
            Lampiran Keputusan Kepala {ctx.data.school.name}
            <br />
            Nomor: {ctx.number}
          </p>
          <DocTable
            head={["No", "Rombel", "Wali kelas", "Ruang"]}
            rows={rows.map((r, i) => [i + 1, r.name, r.homeroom || "-", r.room || "-"])}
          />
        </div>
      </>
    );
  },
  signers: () => [],
};

const receipt: DocTemplate = {
  id: "receipt",
  name: "Kuitansi pembayaran",
  category: "Keuangan",
  description:
    "Bukti pembayaran dengan jumlah terbilang, ditandatangani bendahara. Nomor terbit langsung.",
  series: { format: "KW/{tahun}/{urut:6}", code: "", base: 4812 },
  approval: false,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    {
      key: "payer",
      label: "Diterima dari",
      kind: "text",
      hint: "Kosongkan untuk memakai nama wali murid.",
    },
    { key: "purpose", label: "Untuk pembayaran", kind: "text" },
    { key: "amount", label: "Jumlah", kind: "money" },
    {
      key: "method",
      label: "Cara bayar",
      kind: "select",
      options: ["Tunai", "Transfer bank", "Virtual account", "QRIS", "Potong tabungan"],
    },
    { key: "date", label: "Tanggal", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    payer: "",
    purpose: "SPP bulan November 2026",
    amount: "150000",
    method: "Tunai",
    date: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Kuitansi ${studentOf(v.student, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    const amount = moneyVal(v, "amount");
    return (
      <>
        <div className="mb-4 flex items-end justify-between">
          <p className="doc-text-title doc-accent uppercase">Kuitansi</p>
          <p>No. {ctx.number}</p>
        </div>
        <Facts
          tight
          className="mb-4"
          rows={[
            [
              "Sudah terima dari",
              <strong key="p">{v.payer || s?.guardian || blank("Nama pembayar")}</strong>,
            ],
            ["Untuk murid", s ? `${s.name} (${s.className}, NIS ${s.nis})` : blank("Nama murid")],
            ["Uang sejumlah", <em key="t">{amount ? terbilang(amount) : blank("Terbilang")}</em>],
            ["Untuk pembayaran", val(v, "purpose", "Keperluan")],
            ["Cara bayar", val(v, "method", "Cara bayar")],
          ]}
        />
        <p className="doc-accent-fill doc-rule doc-text-title inline-block border-2 px-4 py-2 tabular-nums">
          {formatRupiah(amount)}
        </p>
      </>
    );
  },
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [treasurerSigner(data)],
};

const invoice: DocTemplate = {
  id: "invoice",
  name: "Surat tagihan",
  category: "Keuangan",
  description: "Rincian tagihan per murid dengan batas bayar, dicetak satu per murid sekelas.",
  series: LETTER("900", 312),
  approval: false,
  bulk: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    {
      key: "items",
      label: "Rincian tagihan",
      kind: "textarea",
      hint: "Satu baris per tagihan: nama | jumlah.",
    },
    { key: "due", label: "Batas pembayaran", kind: "date" },
    { key: "date", label: "Tanggal surat", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    items: "SPP Oktober 2026 | 150000\nSPP November 2026 | 150000\nKegiatan akhir semester | 75000",
    due: "2026-11-20",
    date: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Tagihan ${studentOf(v.student, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    const items = (v.items ?? "")
      .split("\n")
      .map((l) => l.split("|"))
      .filter((p) => p[0]?.trim())
      .map(
        ([name, amount]) => [name!.trim(), Number((amount ?? "").replace(/\D/g, "")) || 0] as const,
      );
    const total = items.reduce((t, [, a]) => t + a, 0);
    return (
      <>
        <LetterHead
          number={ctx.number}
          subject="Pemberitahuan tagihan"
          date={dateText(v, ctx.data.todayIso)}
          city={ctx.data.school.city}
        />
        <p className="mb-4">
          Kepada Yth.
          <br />
          Bapak/Ibu {s?.guardian || blank("Orang tua/wali")}
          <br />
          Orang tua/wali dari <strong>{s?.name || blank("Nama murid")}</strong> (
          {s?.className || blank("Kelas")})
        </p>
        <Para>
          Dengan hormat, bersama ini kami sampaikan rincian kewajiban pembayaran putra/putri
          Bapak/Ibu sebagai berikut:
        </Para>
        <DocTable
          head={["No", "Uraian", "Jumlah"]}
          right={[2]}
          rows={items.map(([n, a], i) => [i + 1, n, formatRupiah(a)])}
          foot={["", "Jumlah", formatRupiah(total)]}
        />
        <Para>
          Mohon pembayaran dapat diselesaikan paling lambat{" "}
          <strong>{v.due ? tanggal(v.due, true) : blank("Batas bayar")}</strong> melalui tata usaha
          atau virtual account sekolah. Abaikan surat ini bila pembayaran sudah dilakukan.
        </Para>
      </>
    );
  },
  signers: (_v, data = DEFAULT_DOC_CONTEXT) => [treasurerSigner(data)],
};

const reportSummary: DocTemplate = {
  id: "report-summary",
  name: "Rapor semester",
  category: "Akademik",
  description:
    "Nilai akhir dan capaian tiap mata pelajaran dari Penilaian, dicetak satu per murid sekelas.",
  series: { format: "RPT/{tahun}/{urut:4}", code: "", base: 0 },
  approval: true,
  bulk: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    {
      key: "semester",
      label: "Semester",
      kind: "select",
      options: ["Ganjil 2026/2027", "Genap 2026/2027"],
    },
    { key: "note", label: "Catatan wali kelas", kind: "textarea" },
    { key: "date", label: "Tanggal rapor", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    semester: "Ganjil 2026/2027",
    note: "Pertahankan semangat belajar dan terus tingkatkan keaktifan di kelas.",
    date: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Rapor ${studentOf(v.student, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    const list = ctx.data.subjects.filter((x) => !x.archived && x.group !== "Pilihan");
    const rows = list.map((x, i) => {
      const n = s && ctx.data.getScore ? ctx.data.getScore(s, `${x.code}|${v.semester}`) : 0;
      const word =
        n >= 90 ? "Sangat baik" : n >= 80 ? "Baik" : n >= 70 ? "Cukup" : "Perlu bimbingan";
      return [i + 1, x.name, s ? n : "-", s ? `${word} dalam menguasai capaian ${x.name}.` : "-"];
    });
    return (
      <>
        <DocTitle title="Laporan Hasil Belajar" sub={v.semester} />
        <div className="mb-2 grid grid-cols-2 gap-x-6">
          <Facts
            tight
            rows={[
              ["Nama", s?.name || blank("Nama murid")],
              ["NIS / NISN", s ? `${s.nis} / ${s.nisn || "-"}` : blank("NIS")],
            ]}
          />
          <Facts
            tight
            rows={[
              ["Kelas", s?.className || blank("Kelas")],
              ["Sekolah", ctx.data.school.name],
            ]}
          />
        </div>
        <DocTable
          head={["No", "Mata pelajaran", "Nilai", "Capaian kompetensi"]}
          right={[2]}
          rows={rows}
        />
        <p className="mt-3 font-bold">Catatan wali kelas</p>
        <p className="doc-rule mb-2 border p-2">{val(v, "note", "Catatan")}</p>
      </>
    );
  },
  signers: (v, data = DEFAULT_DOC_CONTEXT) => {
    const s = studentOf(v.student, data);
    const homeroom = data.rombels.find((r) => r.name === s?.className)?.homeroom || "Wali kelas";
    return [
      { role: "Orang tua/wali,", name: s?.guardian || "........................" },
      { role: "Wali kelas,", name: homeroom },
    ];
  },
};

const certificate: DocTemplate = {
  id: "certificate",
  name: "Piagam penghargaan",
  category: "Kesiswaan",
  description:
    "Piagam untuk juara lomba, murid teladan, atau peserta kegiatan, berukuran A4 mendatar.",
  series: LETTER("421.7", 9),
  orientation: "landscape",
  approval: true,
  fields: [
    { key: "student", label: "Murid", kind: "student" },
    { key: "title", label: "Sebagai", kind: "text", placeholder: "Juara 1" },
    { key: "event", label: "Kegiatan", kind: "text" },
    { key: "date", label: "Tanggal", kind: "date" },
  ],
  defaults: (data = DEFAULT_DOC_CONTEXT) => ({
    student: firstStudent(data)?.id ?? "",
    title: "Juara 1",
    event: "Lomba Cerdas Cermat antarkelas memperingati Hari Pahlawan 2026",
    date: data.todayIso,
  }),
  title: (v, data = DEFAULT_DOC_CONTEXT) =>
    `Piagam ${studentOf(v.student, data)?.name ?? ""}`.trim(),
  body: (v, ctx) => {
    const s = studentOf(v.student, ctx.data);
    return (
      <div className="doc-accent-frame flex flex-1 flex-col items-center px-10 py-8 text-center">
        <p className="doc-text-small uppercase">
          {ctx.data.school.foundation} · {ctx.data.school.name}
        </p>
        <p className="doc-text-display doc-accent mt-6 uppercase">Piagam Penghargaan</p>
        <p className="doc-text-small">Nomor: {ctx.number}</p>
        <p className="mt-8">diberikan kepada</p>
        <p className="doc-text-name mt-2">{s?.name || blank("Nama murid")}</p>
        <p>{s ? `Kelas ${s.className}` : ""}</p>
        <p className="mt-6">sebagai</p>
        <p className="doc-text-title mt-1">{val(v, "title", "Predikat")}</p>
        <p className="mt-2 max-w-xl">{val(v, "event", "Kegiatan")}</p>
        <div className="mt-auto w-full">
          <Signatures
            signers={[principalSigner(ctx.data)]}
            date={dateText(v, ctx.data.todayIso)}
            place={ctx.data.school.city}
            verified={ctx.verified}
            code={ctx.code}
          />
        </div>
      </div>
    );
  },
  signers: () => [],
};

export const TEMPLATES: DocTemplate[] = [
  activeLetter,
  invitation,
  assignment,
  notice,
  recommendation,
  skHomeroom,
  receipt,
  invoice,
  reportSummary,
  certificate,
];

export const templateOf = (id: string) => TEMPLATES.find((t) => t.id === id);

export const CATEGORIES: DocCategory[] = ["Surat", "Kesiswaan", "SK", "Keuangan", "Akademik"];

/** Students a bulk copy runs over: the active pupils of one rombel, by name. */
export const rosterFor = (className: string, data: DocContextData = DEFAULT_DOC_CONTEXT) =>
  data.students
    .filter((s) => !s.archived && (!s.status || s.status === "Aktif") && s.className === className)
    .toSorted((a, b) => a.name.localeCompare(b.name, "id"));

/** One printed sheet: kop, body, signatures and tembusan for one set of values. */
export function DocumentBody({
  template,
  values,
  ctx,
}: {
  template: DocTemplate;
  values: Values;
  ctx: RenderContext;
}) {
  const signers = template.signers(values, ctx.data);
  const issueDate = dateText(values, ctx.data.todayIso);
  return (
    <>
      {ctx.layout.kop && template.orientation !== "landscape" && (
        <Letterhead school={ctx.data.school} />
      )}
      {template.body(values, ctx)}
      {signers.length > 0 && (
        <Signatures
          signers={signers}
          date={issueDate}
          place={ctx.data.school.city}
          verified={ctx.verified}
          code={ctx.code}
        />
      )}
      {ctx.layout.cc && <Copies text={ctx.layout.cc} />}
    </>
  );
}
