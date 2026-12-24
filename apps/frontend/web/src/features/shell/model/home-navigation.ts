import { m } from "@cendekia/i18n/messages";

import {
  AcademicCapOutline,
  BanknotesOutline,
  BookOpenOutline,
  BuildingOffice2Outline,
  CalendarDaysOutline,
  ChatBubbleLeftRightOutline,
  CheckBadgeOutline,
  ClipboardDocumentListOutline,
  ComputerDesktopOutline,
  EnvelopeOutline,
  FingerPrintOutline,
  HomeOutline,
  IdentificationOutline,
  ShoppingBagOutline,
  Squares2X2Outline,
  UserGroupOutline,
  WalletOutline,
} from "../components/heroicons";
import { isEntitled, type ModuleRef, type UnitEntitlement } from "./entitlements";
import type { RoleKey } from "./lenses";
import type { NavGlyph, NavItem } from "./navigation";

/** A topic dashboard in Beranda covers one area of responsibility for a role. */
type TopicKey =
  | "academic"
  | "attendance"
  | "finance"
  | "students"
  | "staff"
  | "savings"
  | "learning"
  | "counseling"
  | "facilities"
  | "library"
  | "canteen"
  | "services";

/** A page every role reaches from Beranda, whatever system it works in. */
type WorkKey = "tasks" | "approvals" | "calendar";

type HomePage = { label: () => string; icon: NavGlyph };

/** Each topic, its glyph, and the modules its figures come from: it shows while one of them is bought. */
const topics: Record<TopicKey, HomePage & { modules: readonly ModuleRef[] }> = {
  academic: {
    label: m.nav_topic_academic,
    icon: AcademicCapOutline,
    modules: [{ module: "grading" }, { module: "academic" }],
  },
  attendance: {
    label: m.nav_topic_attendance,
    icon: FingerPrintOutline,
    modules: [{ module: "attendance" }],
  },
  finance: {
    label: m.nav_topic_finance,
    icon: BanknotesOutline,
    modules: [{ module: "finance" }, { module: "accounting" }],
  },
  students: {
    label: m.nav_topic_students,
    icon: UserGroupOutline,
    modules: [{ module: "affairs" }],
  },
  staff: {
    label: m.nav_topic_staff,
    icon: IdentificationOutline,
    modules: [{ module: "hr" }, { module: "payroll" }],
  },
  savings: {
    label: m.nav_topic_savings,
    icon: WalletOutline,
    modules: [{ module: "finance", part: "savings" }],
  },
  learning: {
    label: m.nav_topic_learning,
    icon: ComputerDesktopOutline,
    modules: [{ module: "learning" }],
  },
  counseling: {
    label: m.nav_topic_counseling,
    icon: ChatBubbleLeftRightOutline,
    modules: [{ module: "affairs" }],
  },
  facilities: {
    label: m.nav_topic_facilities,
    icon: BuildingOffice2Outline,
    modules: [{ module: "administration" }],
  },
  library: { label: m.nav_topic_library, icon: BookOpenOutline, modules: [{ module: "library" }] },
  canteen: {
    label: m.nav_topic_canteen,
    icon: ShoppingBagOutline,
    modules: [{ module: "canteen" }],
  },
  services: {
    label: m.nav_topic_services,
    icon: EnvelopeOutline,
    modules: [{ module: "administration" }],
  },
};

/** Use a clipboard for Tugas and a seal for Persetujuan to distinguish the two destinations. */
const work: Record<WorkKey, HomePage> = {
  tasks: { label: m.nav_tasks, icon: ClipboardDocumentListOutline },
  approvals: { label: m.nav_approvals, icon: CheckBadgeOutline },
  calendar: { label: m.nav_calendar, icon: CalendarDaysOutline },
};

const topicRoute = (key: TopicKey) => `/dashboards/${key}`;
const workRoute = (key: WorkKey) => `/${key}`;

/** The topics of the people who lead a unit or the foundation. */
const leadership: readonly TopicKey[] = [
  "academic",
  "attendance",
  "finance",
  "students",
  "staff",
  "savings",
  "learning",
  "facilities",
];

/** Every staff role gets at least two topics, each one a concern the role answers for (prototype, 9 Dec 2026). */
const roleTopics: Record<RoleKey, readonly TopicKey[]> = {
  superadmin: [...leadership, "counseling", "library", "canteen", "services"],
  principal: [...leadership, "services"],
  foundation_board: leadership,
  operator: ["students", "attendance", "services"],
  treasurer: ["finance", "savings", "canteen"],
  teller: ["savings", "canteen"],
  homeroom_teacher: ["academic", "attendance", "savings"],
  teacher: ["academic", "learning"],
  guardian: [],
  console_staff: [],
};

/** The shared pages each role works in: Tugas for every staff role, Persetujuan for those who decide. */
const roleWork: Record<RoleKey, readonly WorkKey[]> = {
  superadmin: ["tasks", "approvals", "calendar"],
  principal: ["tasks", "approvals", "calendar"],
  foundation_board: ["tasks"],
  operator: ["tasks", "calendar"],
  treasurer: ["tasks"],
  teller: ["tasks"],
  homeroom_teacher: ["tasks", "calendar"],
  teacher: ["tasks", "calendar"],
  guardian: [],
  console_staff: [],
};

/** Roles that come to Cendekia for their own child, whose first page is Beranda itself. */
const family: ReadonlySet<RoleKey> = new Set(["guardian"]);

/**
 * True for a person who comes only for their own child. Locked systems and the foundation's trial are for staff who buy
 * or request modules, so such a person's rail lists only what opens.
 */
export const isFamilyOnly = (roles: readonly RoleKey[]) =>
  roles.length > 0 && roles.every((r) => family.has(r));

/** One titled section of Beranda; with no topics its single section has no title. */
export type HomeGroup = { id: string; label: (() => string) | null; items: NavItem[] };

const unique = <T>(lists: readonly (readonly T[])[]): T[] => [...new Set(lists.flat())];
const page = (route: string, { label, icon }: HomePage): NavItem => ({
  route,
  label,
  icon,
  lenses: [],
});

/**
 * Beranda for a person, as the prototype builds it: the dashboard first, then the topic dashboards of their roles
 * whose modules the scope has bought, under "Dasbor", and the shared pages under "Kerja". A superadmin at the
 * foundation tier reads the foundation's topics. Without topics, one untitled list holds the dashboard and the shared
 * pages.
 */
export function homeGroups(
  roles: readonly RoleKey[],
  entitlements: readonly UnitEntitlement[],
  foundationTier: boolean,
): HomeGroup[] {
  const topicsOf = (role: RoleKey) =>
    role === "superadmin" && foundationTier ? leadership : roleTopics[role];
  const shown = unique(roles.map(topicsOf)).filter((key) =>
    topics[key].modules.some((ref) => isEntitled(entitlements, ref)),
  );
  const shared = unique(roles.map((r) => roleWork[r])).map((key) =>
    page(workRoute(key), work[key]),
  );
  const own = roles.some((r) => family.has(r));
  const dashboard = page("/", {
    label: own ? m.nav_home : shown.length > 0 ? m.nav_summary : m.shell_dashboard,
    icon: own ? HomeOutline : Squares2X2Outline,
  });
  if (shown.length === 0) return [{ id: "home", label: null, items: [dashboard, ...shared] }];
  const dashboards = [dashboard, ...shown.map((key) => page(topicRoute(key), topics[key]))];
  return [
    { id: "dashboards", label: m.nav_dashboards, items: dashboards },
    ...(shared.length > 0 ? [{ id: "work", label: m.nav_work, items: shared }] : []),
  ];
}

/** The modules a Beranda topic dashboard reads, so its address closes when none is bought; undefined for any other route. */
export function topicModules(route: string): readonly ModuleRef[] | undefined {
  const topic = (Object.keys(topics) as TopicKey[]).find((key) => topicRoute(key) === route);
  return topic && topics[topic].modules;
}

/** The name of a Beranda page other than the dashboard, for a page that is not built yet. */
export function homePageLabel(route: string): (() => string) | undefined {
  const topic = (Object.keys(topics) as TopicKey[]).find((key) => topicRoute(key) === route);
  if (topic) return topics[topic].label;
  const shared = (Object.keys(work) as WorkKey[]).find((key) => workRoute(key) === route);
  return shared && work[shared].label;
}
