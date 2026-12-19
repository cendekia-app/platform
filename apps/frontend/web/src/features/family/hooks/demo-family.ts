import { m } from "@cendekia/i18n/messages";
import { useSyncExternalStore } from "react";

import { useActiveUnit } from "~/hooks";

import type {
  FamilySnapshot,
  FamilyRepository,
  ChildCharge,
  ChildProfile,
  ChildTx,
  FamilyPortalData,
  StudentCard,
} from "../model/family-repository";

const DEFAULT_SCHOOL = "SD Bina Bangsa";

function schoolNameOf(unitName?: string | null): string {
  const trimmed = unitName?.trim();
  return trimmed || DEFAULT_SCHOOL;
}

export const CHILD_CHARGES: readonly ChildCharge[] = [
  {
    id: "TG-0331",
    title: "Lomba mewarnai antarkelas",
    category: "Kegiatan sekolah",
    amount: 25_000,
    date: "Sabtu, 14 Nov",
    state: "approve",
    note: "Biaya kertas, krayon, dan konsumsi. Dipotong setelah Anda mengetik PIN wali di meja.",
  },
  {
    id: "TG-0329",
    title: "Iuran bulanan November",
    category: "Iuran bulanan",
    amount: 15_000,
    date: "Selasa, 10 Nov",
    state: "auto",
    note: "Anda setujui dengan PIN di meja, Senin 9 Nov. Dipotong saat diproses.",
  },
  {
    id: "TG-0302",
    title: "LKS semester ganjil",
    category: "Seragam & buku",
    amount: 24_000,
    date: "Senin, 2 Nov",
    state: "done",
    note: "Disetujui Anda, Jumat 30 Okt",
  },
  {
    id: "TG-0287",
    title: "Pameran buku sekolah",
    category: "Kegiatan sekolah",
    amount: 100_000,
    date: "Senin, 19 Okt",
    state: "done",
    note: "Disetujui Anda, Jumat 16 Okt",
  },
  {
    id: "TG-0271",
    title: "Kaus olahraga cadangan",
    category: "Seragam & buku",
    amount: 65_000,
    date: "Senin, 12 Okt",
    state: "declined",
    note: "Anda tolak, sudah beli di luar",
  },
];

export const CHILD_LEDGER: readonly ChildTx[] = [
  {
    day: "Senin, 9 Nov",
    at: "09.52",
    title: "Kantin, nasi goreng dan teh",
    category: "Kantin",
    amount: -6_000,
    balance: 470_000,
    status: "",
  },
  {
    day: "Senin, 9 Nov",
    at: "07.40",
    title: "Setoran lewat wali kelas",
    category: "Setoran",
    amount: 50_000,
    balance: 476_000,
    status: "Sedang dihitung bendahara",
  },
  {
    day: "Senin, 9 Nov",
    at: "07.12",
    title: "Penarikan di meja tabungan",
    category: "Tarik tunai",
    amount: -150_000,
    balance: null,
    status: "Menunggu PIN wali",
  },
  {
    day: "Jumat, 6 Nov",
    at: "11.20",
    title: "Setoran lewat wali kelas",
    category: "Setoran",
    amount: 50_000,
    balance: 426_000,
    status: "",
  },
  {
    day: "Jumat, 6 Nov",
    at: "09.40",
    title: "Kantin, roti dan susu",
    category: "Kantin",
    amount: -5_000,
    balance: 376_000,
    status: "",
  },
  {
    day: "Kamis, 5 Nov",
    at: "09.45",
    title: "Kantin, mi goreng dan air",
    category: "Kantin",
    amount: -7_000,
    balance: 381_000,
    status: "",
  },
  {
    day: "Rabu, 4 Nov",
    at: "10.15",
    title: "Setoran lewat wali kelas",
    category: "Setoran",
    amount: 50_000,
    balance: 388_000,
    status: "",
  },
  {
    day: "Selasa, 3 Nov",
    at: "09.40",
    title: "Kantin, bakwan dan teh",
    category: "Kantin",
    amount: -6_000,
    balance: 338_000,
    status: "",
  },
  {
    day: "Senin, 2 Nov",
    at: "09.02",
    title: "Setoran di meja tabungan",
    category: "Setoran",
    amount: 20_000,
    balance: 344_000,
    status: "",
  },
  {
    day: "Senin, 2 Nov",
    at: "08.10",
    title: "LKS semester ganjil",
    category: "Seragam & buku",
    amount: -24_000,
    balance: 324_000,
    status: "Disetujui ibu",
  },
  {
    day: "Kamis, 29 Okt",
    at: "10.40",
    title: "Setoran lewat wali kelas",
    category: "Setoran",
    amount: 50_000,
    balance: 348_000,
    status: "",
  },
  {
    day: "Senin, 19 Okt",
    at: "08.30",
    title: "Pameran buku sekolah",
    category: "Kegiatan sekolah",
    amount: -100_000,
    balance: 298_000,
    status: "Disetujui ibu",
  },
  {
    day: "Jumat, 16 Okt",
    at: "11.05",
    title: "Setoran lewat wali kelas",
    category: "Setoran",
    amount: 50_000,
    balance: 398_000,
    status: "",
  },
];

export const CHILD_MONTHLY = [
  { label: "Jun", value: 180_000 },
  { label: "Jul", value: 195_000 },
  { label: "Agu", value: 240_000 },
  { label: "Sep", value: 290_000 },
  { label: "Okt", value: 348_000 },
  { label: "Nov", value: 470_000 },
];

export const CHILD_ATTENDANCE = {
  present: 19,
  days: 20,
  sick: 1,
  permit: 0,
  absent: 0,
  late: 2,
  streak: 12,
};

export const CHILD_SCHEDULE = [
  { id: "s1", time: "07.00", title: "Tadarus pagi", meta: "Kelas 4B", state: "done" as const },
  {
    id: "s2",
    time: "07.40",
    title: "Matematika",
    meta: "Bu Siti, pecahan",
    state: "done" as const,
  },
  {
    id: "s3",
    time: "09.20",
    title: "IPAS",
    meta: "Pak Dedi, praktik daun",
    state: "now" as const,
  },
  {
    id: "s4",
    time: "10.40",
    title: "Bahasa Indonesia",
    meta: "Bu Ratna",
    state: "next" as const,
  },
  { id: "s5", time: "12.30", title: "Pramuka", meta: "Lapangan", state: "next" as const },
];

const CHILD_TASKS = [
  {
    subject: "MTK",
    title: "Latihan pecahan senilai",
    due: "Hari ini, 23.59",
    status: "Belum",
    score: "",
  },
  {
    subject: "IPA",
    title: "Laporan pengamatan daun",
    due: "Kamis, 12 Nov",
    status: "Belum",
    score: "",
  },
  {
    subject: "BIN",
    title: "Ringkasan cerita rakyat",
    due: "Jumat, 13 Nov",
    status: "Terkumpul",
    score: "",
  },
  {
    subject: "ING",
    title: "Vocabulary: animals",
    due: "Senin, 9 Nov",
    status: "Dinilai",
    score: "92",
  },
];

export const CHILD_GRADES = [
  { subject: "Matematika", score: 82 },
  { subject: "IPAS", score: 88 },
  { subject: "B. Indonesia", score: 86 },
  { subject: "B. Inggris", score: 92 },
  { subject: "PJOK", score: 90 },
];

export const CHILD_GRADE_AVG = 87.6;

export const CHILD_EXAMS = [
  { id: "e1", time: "16 Nov", title: "Sumatif bab 3 Matematika", meta: "CBT, 60 menit" },
  { id: "e2", time: "18 Nov", title: "Sumatif IPAS", meta: "Tertulis" },
  { id: "e3", time: "7 Des", title: "Sumatif akhir semester", meta: "7–12 Des" },
];

export const CHILD_BILLS = {
  due: 350_000,
  dueDate: "10 Des",
  paidThisYear: 2_450_000,
  items: [
    {
      code: "SPP",
      title: "SPP Desember",
      date: "Jatuh tempo 10 Des",
      status: "Belum",
      amount: 300_000,
    },
    {
      code: "EKS",
      title: "Ekskul robotik",
      date: "Jatuh tempo 10 Des",
      status: "Belum",
      amount: 50_000,
    },
    {
      code: "SPP",
      title: "SPP November",
      date: "Dibayar 4 Nov",
      status: "Lunas",
      amount: 300_000,
    },
  ],
};

export const CHILD_NEWS = [
  { code: "PG", title: "Pentas seni akhir semester", date: "Sabtu, 19 Des", status: "Baru" },
  { code: "RP", title: "Pembagian rapor tengah semester", date: "Jumat, 20 Nov", status: "Baru" },
  { code: "LB", title: "Libur Maulid Nabi", date: "Senin, 16 Nov", status: "Info" },
];

function demoChildProfile(unitName?: string | null): ChildProfile {
  return {
    name: "Aisyah Putri",
    classCode: "4B",
    school: schoolNameOf(unitName),
    homeroom: "Ratna Dewi",
    nis: "2425.0412",
    balance: 470_000,
    canteen: { today: 6_000, limit: 10_000, schoolLimit: 15_000 },
    month: { deposits: 170_000, count: 4, spent: 48_000 },
    spending: [
      {
        id: "canteen",
        name: "Kantin",
        amount: 24_000,
        count: 4,
        note: "Rata-rata Rp 6.000 per hari",
      },
      {
        id: "uniform",
        name: "Seragam & buku",
        amount: 24_000,
        count: 1,
        note: "LKS semester ganjil",
      },
      {
        id: "activity",
        name: "Kegiatan sekolah",
        amount: 0,
        count: 0,
        note: "Belum ada bulan ini",
      },
      { id: "dues", name: "Iuran bulanan", amount: 0, count: 0, note: "Dipotong 10 November" },
    ],
    streak: 6,
  };
}

export function demoFamilyData(unitName?: string | null): FamilyPortalData {
  return {
    child: demoChildProfile(unitName),
    charges: CHILD_CHARGES,
    ledger: CHILD_LEDGER,
    monthly: CHILD_MONTHLY,
  };
}

const initialCard = (): StudentCard => ({
  id: "card-4B-01",
  number: "6011 0409 0001",
  holder: "Aisyah Putri",
  classCode: "4B",
  nis: "2425.0412",
  school: DEFAULT_SCHOOL,
  issued: "Juli 2026",
  validUntil: "Juli 2029",
  status: "Aktif",
  canteenAllowed: true,
  limit: 10_000,
  places: [m.portal_canteen(), m.portal_desk(), m.portal_library()],
});

function createFamilyRepository(): FamilyRepository {
  let snapshot: FamilySnapshot = {
    card: initialCard(),
    log: [],
    tasks: CHILD_TASKS,
    paid: false,
    leave: null,
    rsvp: null,
    practiced: false,
  };
  const listeners = new Set<() => void>();
  let sequence = 0;
  function save(patch: Partial<FamilySnapshot>) {
    snapshot = { ...snapshot, ...patch };
    for (const listener of listeners) listener();
  }
  function update(patch: Partial<StudentCard>, what: string) {
    const id = ++sequence;
    save({
      card: { ...snapshot.card, ...patch },
      log: [{ id, who: m.portal_you(), what, at: m.portal_now() }, ...snapshot.log],
    });
    return id;
  }
  return {
    read: () => snapshot,
    subscribe(listener) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    save,
    update,
    undoFreeze(id) {
      if (snapshot.card.status === "Dibekukan" && snapshot.log[0]?.id === id)
        update({ status: "Aktif" }, m.portal_reactivated_the_card());
    },
    submit(title) {
      const tasks = snapshot.tasks.slice();
      const index = tasks.findIndex((task) => task.title === title && task.status === "Belum");
      if (index < 0) return;
      tasks[index] = { ...tasks[index]!, status: "Terkirim" };
      save({ tasks });
    },
  };
}

const units = new Map<string | null, FamilyRepository>();
export function familyRepository(unit: string | null): FamilyRepository {
  let repo = units.get(unit);
  if (!repo) {
    repo = createFamilyRepository();
    units.set(unit, repo);
  }
  return repo;
}

export function useFamilyState(unitName?: string | null) {
  const [unit] = useActiveUnit();
  const repo = familyRepository(unit);
  const snapshot = useSyncExternalStore(repo.subscribe, repo.read);
  return { ...snapshot, card: { ...snapshot.card, school: schoolNameOf(unitName) }, repo };
}

export function resetFamilyDemo() {
  units.clear();
}

export function taskStatus(status: string) {
  if (status === "Belum") return m.portal_pending_task();
  if (status === "Terkumpul") return m.portal_received();
  if (status === "Dinilai") return m.portal_graded();
  return m.portal_submitted();
}
