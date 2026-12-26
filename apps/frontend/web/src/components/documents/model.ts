import { formatIsoDate } from "@cendekia/i18n";
import { createContext, useContext, useSyncExternalStore } from "react";

import { DEFAULT_SCHOOL_PROFILE, type SchoolProfile } from "~/components/print/school-profile";

export type Values = Record<string, string>;

export type DocCategory = "Surat" | "SK" | "Keuangan" | "Akademik" | "Kesiswaan";

export type DocStatus = "draft" | "review" | "approved" | "returned";

export const STATUS_WORD: Record<DocStatus, string> = {
  draft: "Draf",
  review: "Menunggu",
  approved: "Disetujui",
  returned: "Revisi",
};

export type DocLayout = {
  /** The school's letterhead (kop surat) on top of the first sheet. */
  kop: boolean;
  /** A verification line under the signature once the document is approved (tanda tangan elektronik). */
  esign: boolean;
  font: "times" | "arial" | "bookman";
  paper: "a4" | "f4";
  /** Tembusan, one recipient per line. */
  cc: string;
};

export const DEFAULT_LAYOUT: DocLayout = {
  kop: true,
  esign: true,
  font: "times",
  paper: "a4",
  cc: "",
};

type DocVersion = {
  n: number;
  at: string;
  who: string;
  note: string;
  values: Values;
};

type DocChange = {
  at: string;
  who: string;
  what: string;
  tone?: "success" | "danger";
};

export type DocRecord = {
  id: string;
  archived?: boolean;
  template: string;
  title: string;
  values: Values;
  layout: DocLayout;
  status: DocStatus;
  number?: string;
  /** For a template that prints one copy per student: the rombel the copies are made for. */
  bulk?: string;
  owner: string;
  updated: string;
  /** Why the approver sent it back. */
  reason?: string;
  approvedBy?: string;
  versions: DocVersion[];
  rev?: number;
};

export type DocStudent = {
  id: string;
  name: string;
  nis: string;
  nisn?: string;
  className: string;
  unitId?: string;
  guardian?: string;
  birthPlace?: string;
  birthDate?: string;
  archived?: boolean;
  status?: string;
};

export type DocStaff = {
  id: string;
  name: string;
  position: string;
  kind?: string;
  nip?: string;
  nuptk?: string;
  archived?: boolean;
};

export type DocRombel = {
  id: string;
  name: string;
  grade: string;
  homeroom?: string;
  room?: string;
  unitId?: string;
  archived?: boolean;
};

export type DocSubject = {
  id: string;
  code: string;
  name: string;
  group?: string;
  archived?: boolean;
};

export type DocContextData = {
  school: SchoolProfile;
  students: DocStudent[];
  staff: DocStaff[];
  rombels: DocRombel[];
  subjects: DocSubject[];
  actorName: string;
  todayIso: string;
  getScore?: (student: DocStudent, key: string) => number;
};

export const DEFAULT_DOC_CONTEXT: DocContextData = {
  school: DEFAULT_SCHOOL_PROFILE,
  students: [],
  staff: [],
  rombels: [],
  subjects: [],
  actorName: "Tata usaha",
  todayIso: formatIsoDate(new Date()),
};

export const DocumentDataContext = createContext<DocContextData>(DEFAULT_DOC_CONTEXT);

export function useDocumentData(): DocContextData {
  return useContext(DocumentDataContext);
}

export const stamp = (now = new Date()) =>
  now
    .toLocaleString("id-ID", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })
    .replace(",", "");

/* ── Numbering ────────────────────────────────────────────────────────────── */

const ROMAN = ["I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"];

/** The unit's short code in a letter number: "MI Daru'l Hikam" -> "MI-DH". */
export function unitCode(name = DEFAULT_SCHOOL_PROFILE.short): string {
  const [level, ...rest] = name.replace(/['’]/g, "").split(/\s+/);
  return [
    level,
    rest
      .map((w) => w[0] ?? "")
      .join("")
      .toUpperCase(),
  ]
    .filter(Boolean)
    .join("-");
}

/**
 * Fills a series format: `{urut:3}` sequence padded, `{kode}` classification, `{unit}` school
 * code, `{bulan}` Roman month, `{bulan:2}` month digits, `{tahun}` year.
 */
export function formatNumber(
  format: string,
  seq: number,
  code: string,
  iso = formatIsoDate(new Date()),
  schoolName = DEFAULT_SCHOOL_PROFILE.short,
): string {
  const [y, m] = iso.split("-");
  const unit = unitCode(schoolName);
  return format
    .replace(/\{urut:(\d)\}/g, (_, n: string) => String(seq).padStart(Number(n), "0"))
    .replace(/\{urut\}/g, String(seq))
    .replace(/\{kode\}/g, code)
    .replace(/\{unit\}/g, unit)
    .replace(/\{bulan:2\}/g, m ?? "01")
    .replace(/\{bulan\}/g, ROMAN[Number(m) - 1] ?? "I")
    .replace(/\{tahun\}/g, y ?? String(new Date().getFullYear()));
}

/* ── Dates and diff ───────────────────────────────────────────────────────── */

const MONTHS = [
  "Januari",
  "Februari",
  "Maret",
  "April",
  "Mei",
  "Juni",
  "Juli",
  "Agustus",
  "September",
  "Oktober",
  "November",
  "Desember",
];
const DAYS = ["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"];

/** "2026-11-09" -> "9 November 2026"; anything that is not an ISO date comes back as typed. */
export function tanggal(iso?: string, withDay = false): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(iso ?? "");
  if (!m) return iso ?? "";
  const [, y, mo, d] = m;
  const monthName = MONTHS[Number(mo) - 1];
  if (!monthName) return iso ?? "";
  const text = `${Number(d)} ${monthName} ${y}`;
  if (!withDay) return text;
  const day = DAYS[new Date(Number(y), Number(mo) - 1, Number(d)).getDay()];
  return day ? `${day}, ${text}` : text;
}

/** Fields whose values differ between two sets of values: what a version changed. */
export function changedKeys(a: Values, b: Values): string[] {
  return [...new Set([...Object.keys(a), ...Object.keys(b)])].filter(
    (k) => (a[k] ?? "") !== (b[k] ?? ""),
  );
}

/* ── In-memory document store ────────────────────────────────────────────── */

export type DocumentStore = {
  useAll: () => DocRecord[];
  all: () => DocRecord[];
  get: (id: string) => DocRecord | undefined;
  logOf: (id: string) => DocChange[];
  subscribe: (listener: () => void) => () => void;
  add: (row: Omit<DocRecord, "id"> & { id?: string }, what?: string, who?: string) => DocRecord;
  update: (
    id: string,
    patch: Partial<DocRecord>,
    what?: string,
    who?: string,
    tone?: DocChange["tone"],
  ) => void;
  archive: (id: string, archived: boolean, who?: string) => void;
  reset: (next?: DocRecord[]) => void;
};

const EMPTY_LOG: DocChange[] = [];

export function createDocumentStore(initial: () => DocRecord[] = () => []): DocumentStore {
  let rows = initial();
  let log: Record<string, DocChange[]> = {};
  const listeners = new Set<() => void>();

  const emit = () => {
    listeners.forEach((l) => l());
  };
  const subscribe = (l: () => void) => {
    listeners.add(l);
    return () => {
      listeners.delete(l);
    };
  };
  const appendLog = (id: string, what: string, who = "Tata usaha", tone?: DocChange["tone"]) => {
    log = { ...log, [id]: [{ at: stamp(), who, what, tone }, ...(log[id] ?? [])] };
  };

  return {
    useAll: () => useSyncExternalStore(subscribe, () => rows),
    all: () => rows,
    get: (id) => rows.find((r) => r.id === id),
    logOf: (id) => log[id] ?? EMPTY_LOG,
    subscribe,
    add: (row, what = "membuat dokumen", who = row.owner || "Tata usaha") => {
      const made: DocRecord = {
        ...row,
        id: row.id || `doc-${crypto.randomUUID()}`,
      };
      rows = [made, ...rows];
      appendLog(made.id, what, who, "success");
      emit();
      return made;
    },
    update: (id, patch, what, who = "Tata usaha", tone) => {
      const before = rows.find((r) => r.id === id);
      if (!before) return;
      rows = rows.map((r) => (r.id === id ? Object.assign({}, r, patch) : r));
      if (what) appendLog(id, what, who, tone);
      emit();
    },
    archive: (id, archived, who = "Tata usaha") => {
      const before = rows.find((r) => r.id === id);
      if (!before) return;
      rows = rows.map((r) => (r.id === id ? Object.assign({}, r, { archived }) : r));
      appendLog(
        id,
        archived ? "mengarsipkan" : "mengaktifkan lagi",
        who,
        archived ? "danger" : "success",
      );
      emit();
    },
    reset: (next) => {
      rows = next ?? initial();
      log = {};
      emit();
    },
  };
}

export const documents = createDocumentStore();

/** Reactive hook reading the audit log entries for a single document from `store`. */
export function useDocumentLog(store: DocumentStore, id: string): DocChange[] {
  return useSyncExternalStore(store.subscribe, () => store.logOf(id));
}

/** The next sequence number of a series: a base per series plus the documents already numbered under it. */
export function nextSequence(
  template: string,
  base: number,
  store: DocumentStore = documents,
): number {
  return base + store.all().filter((d) => d.template === template && d.number).length;
}
