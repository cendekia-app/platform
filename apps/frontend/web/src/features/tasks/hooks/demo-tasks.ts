import { moveTask } from "../model/board";
import type { NewWorkTask, TaskPerson, TaskStatus, WorkTask } from "../model/task";
import type { TaskRepository } from "../model/task-repository";

function shortUnitName(unitName?: string | null): string {
  const trimmed = unitName?.trim();
  if (!trimmed) return "Bina Bangsa";
  const stripped = trimmed.replace(/^(TK|KB|PAUD|SD|MI|SMP|MTs|SMA|MA|SMK)\s+/i, "").trim();
  return stripped || trimmed;
}

const DEMO_TODAY_ISO = "2026-11-09";

const DEMO_STAFF: readonly TaskPerson[] = [
  { id: "admin", name: "Hana Prameswari", roleLabel: "Admin utama" },
  { id: "maryam", name: "Maryam Fauziah", roleLabel: "Kepala sekolah" },
  { id: "sri", name: "Sri Rahayu", roleLabel: "Bendahara" },
  { id: "andi", name: "Andi Pratama", roleLabel: "Petugas tabungan" },
  { id: "ratna", name: "Ratna Dewi", roleLabel: "Wali kelas" },
  { id: "dedi", name: "Dedi Hermawan", roleLabel: "Waka kurikulum" },
  { id: "siti", name: "Siti Aminah", roleLabel: "Guru" },
  { id: "rina", name: "Rina Putri", roleLabel: "Guru" },
  { id: "agus", name: "Agus Salim", roleLabel: "Waka kesiswaan" },
  { id: "laila", name: "Laila Hasanah", roleLabel: "Guru BK" },
  { id: "fadilah", name: "Nur Fadilah", roleLabel: "Operator" },
  { id: "wulan", name: "Wulan Sari", roleLabel: "Tata usaha" },
  { id: "euis", name: "Euis Komalasari", roleLabel: "Pustakawan" },
  { id: "lilis", name: "Lilis Suryani", roleLabel: "Bendahara BOS" },
  { id: "rudi", name: "Rudi Kurniawan", roleLabel: "Kepegawaian" },
  { id: "fajar", name: "Fajar Nugraha", roleLabel: "Admin IT" },
  { id: "dewi", name: "Dewi Lestari", roleLabel: "Kantin" },
];

const c = (id: string, text: string, done = false) => ({ id, text, done });

const SEED_TASKS: readonly WorkTask[] = [
  {
    id: "w1",
    title: "Hitung amplop Kelas 4B dan 3D",
    note: "Rp 1.885.000 sudah di meja bendahara.",
    status: "todo",
    priority: "high",
    assignees: ["sri"],
    creator: "sri",
    due: "2026-11-09",
    dueTime: "15.00",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/savings/handovers", label: "Serah terima" },
    order: 0,
  },
  {
    id: "w2",
    title: "Susun jadwal remedial STS kelas 5",
    note: "Tiga mapel: Matematika, IPAS, B. Inggris. Pakai ruang 5A dan 5B setelah jam 12.",
    status: "todo",
    priority: "high",
    assignees: ["dedi", "ratna"],
    creator: "maryam",
    due: "2026-11-11",
    module: "Penilaian",
    checklist: [
      c("a", "Daftar murid remedial per mapel", true),
      c("b", "Pilih slot dan ruang"),
      c("c", "Kirim jadwal ke wali murid"),
    ],
    comments: 4,
    order: 1,
  },
  {
    id: "w3",
    title: "Siapkan bahan rapat dewan guru",
    note: "Agenda: hasil STS, persiapan rapor, kegiatan Hari Guru.",
    status: "doing",
    priority: "normal",
    assignees: ["wulan"],
    creator: "maryam",
    due: "2026-11-09",
    dueTime: "12.00",
    module: "Persuratan",
    checklist: [c("a", "Undangan", true), c("b", "Daftar hadir", true), c("c", "Slide hasil STS")],
    comments: 2,
    order: 0,
  },
  {
    id: "w4",
    title: "Cek kelengkapan data murid baru semester 2",
    status: "todo",
    priority: "normal",
    assignees: ["fadilah"],
    creator: "maryam",
    due: "2026-11-13",
    module: "Data induk",
    checklist: [c("a", "NISN 12 murid"), c("b", "KK dan akta")],
    comments: 0,
    order: 2,
  },
  {
    id: "w5",
    title: "Rekap kehadiran guru Oktober untuk TPG",
    status: "review",
    priority: "high",
    assignees: ["rudi"],
    creator: "maryam",
    due: "2026-11-10",
    module: "Kepegawaian",
    checklist: [
      c("a", "Tarik rekap mesin presensi", true),
      c("b", "Cocokkan dengan izin dan dinas luar", true),
    ],
    comments: 3,
    order: 0,
  },
  {
    id: "w6",
    title: "Pesan konsumsi Hari Guru 25 November",
    note: "Perkiraan 52 orang. Anggaran sudah di RKAS pos kegiatan.",
    status: "todo",
    priority: "low",
    assignees: ["agus", "dewi"],
    creator: "agus",
    due: "2026-11-20",
    module: "Kesiswaan",
    checklist: [],
    comments: 1,
    order: 3,
  },
  {
    id: "w7",
    title: "Perbaiki proyektor ruang 4B",
    status: "doing",
    priority: "normal",
    assignees: ["andi"],
    creator: "ratna",
    due: "2026-11-10",
    module: "Sarpras",
    checklist: [c("a", "Cek kabel HDMI", true), c("b", "Ganti lampu bila perlu")],
    comments: 2,
    order: 1,
  },
  {
    id: "w8",
    title: "Unggah nilai harian IPAS kelas 4",
    status: "done",
    priority: "normal",
    assignees: ["ratna"],
    creator: "dedi",
    due: "2026-11-06",
    module: "Penilaian",
    checklist: [],
    comments: 0,
    order: 0,
  },
  {
    id: "w9",
    title: "Setujui pembayaran seragam",
    note: "Rp 2.750.000 ke Koperasi {unit}.",
    status: "review",
    priority: "high",
    assignees: ["maryam"],
    creator: "sri",
    due: "2026-11-09",
    module: "Tagihan",
    checklist: [],
    comments: 1,
    source: { route: "/approvals", label: "Persetujuan" },
    order: 1,
  },
  {
    id: "w10",
    title: "Jadwalkan konseling 3 murid alpa beruntun",
    status: "todo",
    priority: "high",
    assignees: ["laila"],
    creator: "agus",
    due: "2026-11-10",
    module: "Bimbingan",
    checklist: [c("a", "Hubungi wali murid"), c("b", "Catat sesi pertama")],
    comments: 2,
    order: 4,
  },
  {
    id: "w11",
    title: "Kirim laporan BOS triwulan 3",
    status: "done",
    priority: "high",
    assignees: ["lilis"],
    creator: "maryam",
    due: "2026-11-05",
    module: "Dana BOS",
    checklist: [],
    comments: 5,
    order: 1,
  },
  {
    id: "w12",
    title: "Ingatkan wali kelas 6C soal amplop",
    note: "Rp 880.000 di Bu Lestari sejak Jumat.",
    status: "todo",
    priority: "normal",
    assignees: [],
    creator: "sri",
    due: "2026-11-06",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    order: 5,
  },
  {
    id: "w13",
    title: "Data peminjaman buku untuk akreditasi",
    status: "doing",
    priority: "low",
    assignees: ["euis"],
    creator: "maryam",
    due: "2026-11-18",
    module: "Perpustakaan",
    checklist: [c("a", "Rekap Juli sampai Oktober", true), c("b", "Grafik per kelas")],
    comments: 0,
    order: 2,
  },
  {
    id: "w14",
    title: "Selesaikan selisih Kelas 5B",
    note: "Uang fisik kurang Rp 10.000.",
    status: "todo",
    priority: "high",
    assignees: ["sri"],
    creator: "sri",
    due: "2026-11-09",
    dueTime: "15.00",
    module: "Tabungan",
    checklist: [],
    comments: 1,
    source: { route: "/savings/handovers", label: "Serah terima" },
    order: 6,
  },
  {
    id: "w15",
    title: "2 potongan seragam menunggu wali",
    note: "Fikri Maulana dan Salsa Ramadhani, Kelas 4B.",
    status: "doing",
    priority: "normal",
    assignees: ["sri"],
    creator: "sri",
    due: "2026-11-13",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/savings/deductions", label: "Potongan" },
    order: 7,
  },
  {
    id: "w16",
    title: "Tutup kas hari ini",
    note: "Hitung brankas lalu kunci.",
    status: "todo",
    priority: "high",
    assignees: ["sri"],
    creator: "sri",
    due: "2026-11-09",
    dueTime: "15.00",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/savings/closing", label: "Tutup kas" },
    order: 8,
  },
  {
    id: "w17",
    title: "Putuskan 2 usulan keperluan",
    note: "Sampul rapor dan menonaktifkan iuran Pramuka.",
    status: "review",
    priority: "normal",
    assignees: ["maryam"],
    creator: "sri",
    due: "2026-11-10",
    module: "Tabungan",
    checklist: [],
    comments: 2,
    source: { route: "/approvals", label: "Persetujuan" },
    order: 2,
  },
  {
    id: "w18",
    title: "Putuskan perubahan batas penarikan",
    note: "Dari Rp 500.000 menjadi Rp 750.000 per hari.",
    status: "review",
    priority: "low",
    assignees: ["maryam"],
    creator: "sri",
    due: "2026-11-30",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/approvals", label: "Persetujuan" },
    order: 3,
  },
  {
    id: "w19",
    title: "Penarikan Aisyah menunggu PIN wali",
    note: "Rp 150.000, wali datang pukul 13.30.",
    status: "doing",
    priority: "high",
    assignees: ["andi"],
    creator: "andi",
    due: "2026-11-09",
    dueTime: "13.30",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/savings/withdrawals", label: "Penarikan" },
    order: 3,
  },
  {
    id: "w20",
    title: "Serahkan laci ke bendahara",
    note: "Rp 555.000 di laci.",
    status: "todo",
    priority: "normal",
    assignees: ["andi"],
    creator: "sri",
    due: "2026-11-09",
    dueTime: "14.00",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/teller-desk/handover", label: "Kas meja" },
    order: 9,
  },
  {
    id: "w21",
    title: "Serahkan amplop setoran 4B",
    note: "3 murid belum setor hari ini.",
    status: "todo",
    priority: "normal",
    assignees: ["ratna"],
    creator: "sri",
    due: "2026-11-09",
    dueTime: "14.00",
    module: "Tabungan",
    checklist: [],
    comments: 0,
    source: { route: "/finance/savings", label: "Kelas hari ini" },
    order: 10,
  },
  {
    id: "w22",
    title: "Lengkapi wali untuk 8 murid",
    note: "Tanpa wali, PIN wali tidak bisa dibuat.",
    status: "doing",
    priority: "normal",
    assignees: ["fadilah"],
    creator: "fadilah",
    due: "2026-11-13",
    module: "Data induk",
    checklist: [],
    comments: 0,
    source: { route: "/people/students", label: "Data murid" },
    order: 4,
  },
  {
    id: "w23",
    title: "Cetak kartu untuk 3 murid pindahan",
    note: "Kelas 2A, 3C dan 5B.",
    status: "todo",
    priority: "low",
    assignees: [],
    creator: "fadilah",
    due: "2026-11-13",
    module: "Data induk",
    checklist: [],
    comments: 0,
    source: { route: "/savings/accounts", label: "Kartu murid" },
    order: 11,
  },
  {
    id: "w24",
    title: "Laporan tabungan Oktober untuk kepala sekolah",
    note: "Saldo, partisipasi per kelas, dan 3 rekening tidak aktif.",
    status: "review",
    priority: "normal",
    assignees: ["sri"],
    creator: "maryam",
    due: "2026-11-10",
    module: "Tabungan",
    checklist: [c("a", "Tarik laporan bulanan", true), c("b", "Tulis catatan selisih", true)],
    comments: 2,
    order: 4,
  },
  {
    id: "w25",
    title: "Cocokkan mutasi bank Oktober",
    status: "done",
    priority: "normal",
    assignees: ["sri"],
    creator: "sri",
    due: "2026-11-06",
    module: "Buku kas",
    checklist: [c("a", "Unduh mutasi", true), c("b", "Tandai yang cocok", true)],
    comments: 0,
    order: 2,
  },
  {
    id: "w26",
    title: "Tanda tangani SK pembagian tugas mengajar semester 2",
    note: "Draf dari Pak Dedi, 31 guru.",
    status: "doing",
    priority: "high",
    assignees: ["maryam"],
    creator: "dedi",
    due: "2026-11-11",
    module: "Kepegawaian",
    checklist: [c("a", "Periksa beban jam per guru", true), c("b", "Tanda tangan elektronik")],
    comments: 3,
    order: 5,
  },
  {
    id: "w27",
    title: "Supervisi kelas 5B dan 6A",
    status: "todo",
    priority: "normal",
    assignees: ["maryam", "dedi"],
    creator: "maryam",
    due: "2026-11-12",
    dueTime: "08.00",
    module: "Akademik",
    checklist: [c("a", "Lembar observasi"), c("b", "Jadwal dengan guru")],
    comments: 0,
    order: 12,
  },
];

function initialTasks(unitShort: string): WorkTask[] {
  const result: WorkTask[] = [];
  for (const task of SEED_TASKS) {
    result.push({
      ...task,
      note: task.note?.replace("{unit}", unitShort),
      assignees: [...task.assignees],
      checklist: task.checklist.map((entry) => ({
        id: entry.id,
        text: entry.text,
        done: entry.done,
      })),
    });
  }
  return result;
}

export function personById(people: readonly TaskPerson[], id: string): TaskPerson {
  return people.find((person) => person.id === id) ?? people[0]!;
}

export function personIdByName(people: readonly TaskPerson[], name?: string | null): string {
  const normalized = name?.trim().toLowerCase();
  if (!normalized) return people[0]?.id ?? "admin";
  return (
    people.find((person) => person.name.toLowerCase() === normalized)?.id ??
    people[0]?.id ??
    "admin"
  );
}

export function demoTasks(unitName?: string | null): TaskRepository {
  const unitShort = shortUnitName(unitName);
  let tasks = initialTasks(unitShort);
  let seq = 28;

  return {
    todayIso: DEMO_TODAY_ISO,
    people: DEMO_STAFF,
    list: () => [...tasks],
    move(id: string, to: TaskStatus, beforeId?: string): WorkTask[] {
      tasks = moveTask(tasks, id, to, beforeId);
      return [...tasks];
    },
    update(id: string, patch: Partial<WorkTask>): WorkTask[] {
      tasks = tasks.map((task) => (task.id === id ? { ...task, ...patch } : task));
      return [...tasks];
    },
    add(input: NewWorkTask): WorkTask {
      const order =
        Math.max(-1, ...tasks.filter((task) => task.status === input.status).map((t) => t.order)) +
        1;
      const created: WorkTask = { ...input, id: `w${String(seq++)}`, order };
      tasks = [...tasks, created];
      return created;
    },
    restore(task: WorkTask): WorkTask[] {
      if (tasks.some((item) => item.id === task.id)) return [...tasks];
      tasks = [...tasks, task];
      return [...tasks];
    },
    remove(id: string): WorkTask[] {
      tasks = tasks.filter((task) => task.id !== id);
      return [...tasks];
    },
  };
}
