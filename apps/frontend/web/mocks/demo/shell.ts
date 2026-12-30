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
 * The demo person: the prototype's synthetic demo account, a superadmin, so both show the same person with the same
 * menu. Inside one unit a superadmin opens every page the school runs; at the foundation tier (the overview), the
 * foundation's own pages, every unit's people and data, quality, settings and the Cendekia account (prototype access
 * rules, 10 Dec 2026). Family and pupil views stay the families' own.
 */
const person = "Hana Prameswari";
type DemoPersona = "principal" | "homeroom_teacher" | "superadmin" | "guardian" | "student";

export function activeDemoPersona(): DemoPersona {
  if (typeof window === "undefined") return "superadmin";
  const raw = new URLSearchParams(window.location.search).get("persona");
  if (raw === "principal" || raw === "homeroom_teacher" || raw === "guardian" || raw === "student")
    return raw;
  return "superadmin";
}

function personForPersona(persona: DemoPersona): string {
  if (persona === "homeroom_teacher") return "Rina";
  if (persona === "guardian") return "Rina Putri";
  if (persona === "student") return "Aisyah Putri";
  return person;
}
const foundationTier = new Set([
  "foundation-org",
  "foundation-finance",
  "subscription",
  "relationship",
  "quality",
  "institution",
  "people-data",
  "data-quality",
  "access",
  "configuration",
  "integration",
]);
const foundationOnly = new Set([
  "foundation-org",
  "foundation-finance",
  "subscription",
  "relationship",
]);

/** What the superadmin may do inside one unit beyond the actions of its pages. */
const unitActions = [
  "finance.handover.count",
  "finance.handover.resolve",
  "finance.handover.correct",
  "finance.day_close.lock",
  "document.upload.create",
  "setting.numbering.update",
  "setting.custom_field.create",
  "setting.custom_field.update",
  "setting.policy.propose",
  "setting.policy.approve",
  "people.staff.list",
  "roster.enrolment.read",
  "academic.subject.update",
  "academic.teaching.update",
  "academic.timetable.update",
  "academic.pupil_group.update",
  "academic.journal.update",
  "accounting.book.update",
  "accounting.entry.create",
  "quality.evaluation.update",
  "quality.evaluation.finish",
  "quality.grant.update",
  "quality.grant.approve",
  "quality.grant.record",
  "consolidation.policies.read",
  "consolidation.policies.confirm",
  "consolidation.audit.read",
  "consolidation.audit.answer",
  "roster.rollover.create",
  "roster.rollover.rollback",
  "audit.sensitive_read.read",
  "audit.entry.export",
  "attendance.monthly_report.read",
  "attendance.semester_recap.read",
  "attendance.correction_request.read",
  "privacy.consent.read",
  "privacy.consent.record",
  "privacy.request.read",
  "privacy.request.create",
  "privacy.request.update",
  "privacy.request.refuse",
  "people.student.list",
  "people.student.reveal",
  "people.student.transfer",
  "people.student.graduate",
  "people.student.withdraw",
  "people.guardian.list",
  "people.guardian.update",
  "people.guardian.match",
  "people.guardian.set_pin",
  "people.guardian.reset_pin",
  "people.guardian_link.create",
  "people.guardian_link.update",
  "people.guardian_link.end",
  "people.transfer.accept",
  "people.transfer.decline",
  "finance.account.update_status",
  "finance.withdrawal.approve",
  "finance.withdrawal.cancel",
  "finance.fee_receipt.read",
  "finance.fee_correction.read",
  "finance.fee_correction.propose",
  "finance.fee_deposit.read",
  "finance.fee_contribution.record",
  "finance.fee_handover.resolve",
  "org.official.read",
  "notify.delivery.retry",
  "notify.notification.read",
  "notify.notification.update",
  "billing.support_question.read",
  "billing.support_question.create",
];

/** What the superadmin (or demo guardian/student persona) may open in one unit, or at the foundation tier (null). */
export function accessOf(unitId: string | null, persona: DemoPersona = "superadmin"): Access {
  if (persona === "homeroom_teacher")
    return {
      roles: [persona],
      readOnly: false,
      permissions: [
        { key: "org.unit.read", relation: "all" },
        { key: "org.official.read", relation: "all" },
        { key: "notify.notification.read", relation: "own" },
        { key: "notify.notification.update", relation: "own" },
        { key: "roster.class_group.read", relation: "own" },
        { key: "attendance.register.read", relation: "all" },
        { key: "attendance.register.create", relation: "all" },
        { key: "attendance.correction.create", relation: "all" },
        { key: "attendance.semester_recap.read", relation: "own" },
        { key: "attendance.correction_request.read", relation: "own" },
        { key: "attendance.correction_request.create", relation: "own" },
        ...["gradebook.read", "gradebook.update", "gradebook.submit", "gradebook.return"]
          .concat(["report_card.read", "report_card.update", "report_card.submit"])
          .map((key) => ({ key: `grading.${key}`, relation: "own" as const })),
        { key: "communication.announcement.read", relation: "all" },
        ...["create", "update", "publish", "withdraw"].map((action) => ({
          key: `communication.announcement.${action}`,
          relation: "own" as const,
        })),
        { key: "billing.support_question.read", relation: "own" },
        { key: "billing.support_question.create", relation: "own" },
      ],
    };
  if (persona === "guardian" || persona === "student") {
    return { roles: ["guardian"], readOnly: true, permissions: [] };
  }
  if (persona === "principal") {
    return {
      roles: [persona],
      readOnly: false,
      permissions: [
        "access.membership.read",
        "access.membership.update",
        "access.support_grant.read",
        "access.support_grant.create",
        "auth.account.read",
        "auth.invitation.read",
        "auth.invitation.create",
        "auth.account.reset",
        "auth.account.reactivate",
        "auth.account.deactivate",
        "auth.invitation.resend",
        "auth.invitation.revoke",
        "people.staff.list",
        "org.unit.read",
      ].map((key) => ({ key, relation: "all" })),
    };
  }
  const opens = (id: string) =>
    unitId === null ? foundationTier.has(id) : !foundationOnly.has(id);
  const features = sections.filter((s) => opens(s.id)).flatMap((s) => s.features);
  // Pages check reads (custody, tasks) as well as writes and their named actions, so grant all three.
  return {
    roles: [persona],
    readOnly: false,
    permissions: [
      ...new Set(
        features.flatMap((f) =>
          f.permission === "finance.weekly_report"
            ? ["finance.weekly_report.read"]
            : [
                `${f.permission}.read`,
                f.permission === "finance.report"
                  ? "finance.report.export"
                  : `${f.permission}.create`,
              ].concat(f.actions ?? []),
        ),
      ),
      ...(unitId ? unitActions : ["admission.central.read"]),
    ].map((key) => ({
      key,
      relation: "all",
    })),
  };
}

/**
 * The work waiting behind the pages, as the prototype's demo counts it: the superadmin's tasks and approvals (an
 * urgent count: something is blocked until someone acts) and the queues of the pages it opens.
 */
const waiting = {
  "/tasks": { count: 3 },
  "/approvals": { count: 4, urgent: true },
  "/people-data/students": { count: 8 },
  "/data-quality/cards": { count: 4 },
  "/savings/handovers": { count: 3 },
  "/savings/withdrawals": { count: 2, urgent: true },
  "/savings/deductions": { count: 2 },
  "/billing/receivables": { count: 6 },
  "/attendance/leave": { count: 3 },
  "/counseling/cases": { count: 2 },
  "/hris/leave": { count: 4 },
  "/administration/requests": { count: 5 },
  "/library/circulation": { count: 6 },
  "/cbt/monitor": { count: 2, urgent: true },
  "/subscription/invoices": { count: 1 },
  "/relationship/support": { count: 1 },
} as const;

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
  const retried = new Map<string, string>();
  return {
    getWorkspace: async () => {
      const data = store.read();
      const persona = activeDemoPersona();
      return {
        foundation: data.foundation,
        foundationId: "demo-foundation",
        units: data.units.map((u) => ({
          id: u.id,
          name: u.name,
          level: u.level.toUpperCase(),
          students: data.students.filter((s) => s.unitId === u.id).length,
        })),
        // The anonymous demo has no account whose workspace we can remember.
        accountId:
          typeof window !== "undefined" &&
          new URLSearchParams(window.location.search).get("persona") === persona
            ? "demo-" + persona
            : undefined,
        acrossUnits: persona === "superadmin" || persona === "principal",
        person: personForPersona(persona),
        trial,
      };
    },
    getContext: async (unitId) => {
      const data = store.read();
      const persona = activeDemoPersona();
      const units = data.units.filter((u) => unitId === null || u.id === unitId);
      // The foundation runs the Yayasan module itself, so the overview has it on top of its units' modules.
      const own: UnitEntitlement[] =
        unitId === null && data.foundation ? [{ module: "consolidation", state: "active" }] : [];
      return {
        entitlements: [...entitlementsOf(units), ...own],
        flags: [
          { key: "finance.teller_deposit", enabled: true },
          { key: "finance.cash_custody", enabled: true },
          { key: "finance.day_close", enabled: true },
          { key: "finance.deduction", enabled: true },
          { key: "finance.withdrawal", enabled: true },
          { key: "attendance.daily_register", enabled: true },
          { key: "finance.fees", enabled: true },
          { key: "roster.rollover", enabled: true },
          { key: "finance.payout", enabled: true },
          { key: "admission.office", enabled: true },
          { key: "admission.central", enabled: true },
          { key: "grading.report_cards", enabled: true },
          { key: "communication.announcements", enabled: true },
          { key: "people.cards", enabled: true },
          { key: "academic.timetable", enabled: true },
          { key: "exam.paper_exams", enabled: true },
          { key: "learning.class_work", enabled: true },
          { key: "affairs.student_life", enabled: true },
          { key: "affairs.counselling", enabled: true },
          { key: "administration.office", enabled: true },
          { key: "library.circulation", enabled: true },
          { key: "hr.staff_office", enabled: true },
          { key: "payroll.pay_runs", enabled: true },
          { key: "accounting.books", enabled: true },
          { key: "quality.leadership", enabled: true },
          { key: "consolidation.foundation", enabled: true },
          { key: "consolidation.governance", enabled: true },
          { key: "billing.help_guides", enabled: true },
          { key: "billing.support_questions", enabled: true },
          { key: "importer.school_copy", enabled: true },
        ],
        access: accessOf(unitId, persona),
      };
    },
    getNotices: async (unitId) =>
      noticesOf(scopeOf(store.read(), unitId)).map((n) =>
        Object.assign({}, n, {
          path: "/tasks",
          unread: n.unread && !read.has(n.id),
        }),
      ),
    markNoticeRead: async (_unit, id) => {
      read.add(id);
    },
    deliveries: {
      list: async (unit, status) => {
        const failed = {
          id: unit + "-failed",
          maskedAddress: "s***@example.invalid",
          template: "invitation" as const,
          queuedAt: "2026-11-09T07:00:00Z",
          status: "failed" as const,
        };
        const rows = [...retried]
          .filter(([, id]) => id === failed.id)
          .map(([id, retryOf]) =>
            Object.assign({}, failed, { id, retryOf, status: "queued" as const }),
          );
        return { items: [...rows, failed].filter((item) => !status || item.status === status) };
      },
      retry: async (_unit, id, key) => {
        retried.set(key, id);
      },
    },
    markNoticesRead: async (unitId) => {
      for (const n of noticesOf(scopeOf(store.read(), unitId))) read.add(n.id);
    },
    getAssistant: async () => assistant,
    // The demo has no principal or admin to receive it; the request is accepted so the flow can be tried.
    requestSystem: async () => {},
    getCounts: async (unitId) => ({
      ...waiting,
      // Each unit has two class groups whose deposits wait to be recorded.
      "/finance/savings": { count: unitId === null ? 2 * store.read().units.length : 2 },
    }),
  };
}
