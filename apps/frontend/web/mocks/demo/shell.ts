import { sections } from "~/features/shell/model/catalogue";
import type { UnitEntitlement } from "~/features/shell/model/entitlements";
import type { Access } from "~/features/shell/model/lenses";
import type {
  AssistantScript,
  Notice,
  ShellRepository,
} from "~/features/shell/model/shell-repository";

import type { DemoData } from "./seed";
import type { DemoStore } from "./store";

/**
 * The demo person: the foundation's administrator, who acts across every unit and may write on every page the
 * catalogue lists for staff. The prototype's synthetic demo account, so both show the same person.
 */
const person = "Hana Prameswari";
const access: Access = {
  roles: ["operator"],
  readOnly: false,
  permissions: [...new Set(sections.flatMap((s) => s.features.map((f) => f.permission)))].map(
    (resource) => ({ key: `${resource}.create`, relation: "all" }),
  ),
};

/**
 * The entitlement rows of `units`, as `listUnitEntitlements` would answer for one unit; for the foundation overview
 * the modules any unit has. A module with no parts listed counts every part as bought.
 */
export function entitlementsOf(units: DemoData["units"]): UnitEntitlement[] {
  const parts = new Map<string, Set<string> | null>();
  for (const unit of units) {
    for (const [module, own] of Object.entries(unit.modules)) {
      const seen = parts.get(module);
      if (own.length === 0 || seen === null) parts.set(module, null);
      else parts.set(module, new Set([...(seen ?? []), ...own]));
    }
  }
  return [...parts].map(([module, bought]): UnitEntitlement =>
    bought ? { module, state: "active", parts: [...bought] } : { module, state: "active" },
  );
}

/** The trial the demo foundation is running: Pembelajaran, ending on 21 December 2026, four fifths through. */
const trial = {
  plan: "Pembelajaran",
  system: "learning" as const,
  until: "2026-12-21",
  elapsed: 80,
};

/**
 * Synthetic notices for one scope (a unit, or the foundation overview), newest first; ids carry the scope so each
 * keeps its own read state. The overview has its own list, as in the prototype, rather than every unit's at once.
 */
function noticesOf(unit: { id: string; name: string }): Notice[] {
  return [
    {
      id: `${unit.id}:deposits`,
      kind: "money",
      title: "Setoran kelas tercatat",
      body: `Setoran tabungan ${unit.name} hari ini sudah masuk buku kas.`,
      at: "2026-12-12T09:15:00+07:00",
      unread: true,
    },
    {
      id: `${unit.id}:attendance`,
      kind: "alert",
      title: "Presensi belum lengkap",
      body: "Dua rombel belum mengisi presensi pagi.",
      at: "2026-12-12T08:05:00+07:00",
      unread: true,
    },
    {
      id: `${unit.id}:report`,
      kind: "academic",
      title: "Rapor siap diperiksa",
      body: "Wali kelas mengirim rapor semester ganjil untuk diperiksa.",
      at: "2026-12-11T15:40:00+07:00",
      unread: true,
    },
    {
      id: `${unit.id}:meeting`,
      kind: "calendar",
      title: "Rapat orang tua",
      body: "Rapat orang tua murid dijadwalkan Sabtu pukul 09.00.",
      at: "2026-12-10T10:00:00+07:00",
      unread: false,
    },
  ];
}

/** What the demo assistant offers: questions about the demo school, each with a short answer from the seed. */
const assistant: AssistantScript = {
  suggestions: [
    {
      prompt: "Ringkas setoran tabungan minggu ini",
      answer:
        "Setoran minggu ini tercatat di setiap rombel. Buka Setoran Kelas untuk melihat rinciannya per murid.",
    },
    {
      prompt: "Rombel mana yang belum mengisi presensi?",
      answer: "Dua rombel belum mengisi presensi pagi ini. Wali kelasnya sudah menerima pengingat.",
    },
    {
      prompt: "Apa yang perlu saya periksa hari ini?",
      answer:
        "Ada rapor semester ganjil yang menunggu diperiksa dan satu rapat orang tua pada hari Sabtu.",
    },
  ],
};

/** The scope notices belong to: the unit, or for the overview the foundation itself. */
function scopeOf(data: DemoData, unitId: string | null): { id: string; name: string } {
  const unit = data.units.find((u) => u.id === unitId);
  return unit ?? { id: "foundation", name: data.foundation ?? "" };
}

/** The shell's demo adapter: the tenant's foundation and units, and each unit's entitlements. */
export function createDemoShell(store: DemoStore): ShellRepository {
  // The notices the person has read in this visit.
  const read = new Set<string>();
  return {
    getWorkspace: async () => {
      const data = store.read();
      return {
        foundation: data.foundation,
        units: data.units.map((u) => ({
          id: u.id,
          name: u.name,
          level: u.level.toUpperCase(),
          students: data.students.filter((s) => s.unitId === u.id).length,
        })),
        acrossUnits: true,
        person,
        trial,
      };
    },
    getContext: async (unitId) => {
      const units = store.read().units.filter((u) => unitId === null || u.id === unitId);
      return { entitlements: entitlementsOf(units), flags: [], access };
    },
    getNotices: async (unitId) =>
      noticesOf(scopeOf(store.read(), unitId)).map((n) =>
        read.has(n.id) ? Object.assign(n, { unread: false }) : n,
      ),
    markNoticesRead: async (unitId) => {
      for (const n of noticesOf(scopeOf(store.read(), unitId))) read.add(n.id);
    },
    getAssistant: async () => assistant,
    // Each unit has two class groups whose deposits wait to be recorded.
    // The demo has no principal or admin to receive it; the request is accepted so the flow can be tried.
    requestSystem: async () => {},
    getCounts: async (unitId) => ({
      "/finance/savings": { count: unitId === null ? 2 * store.read().units.length : 2 },
    }),
  };
}
