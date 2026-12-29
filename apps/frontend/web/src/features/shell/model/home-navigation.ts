import { m } from "@cendekia/i18n/messages";

import type { PagePath } from "~/lib/page-path";

import {
  CalendarDaysOutline,
  CheckBadgeOutline,
  ClipboardDocumentListOutline,
  HomeOutline,
  Squares2X2Outline,
} from "../components/heroicons";
import type { RoleKey } from "./lenses";
import type { NavGlyph, NavItem } from "./navigation";

/** A page every role reaches from Beranda, whatever system it works in. */
type WorkKey = "tasks" | "approvals" | "calendar";

type HomePage = { label: () => string; icon: NavGlyph };

/** Use a clipboard for Tugas and a seal for Persetujuan to distinguish the two destinations. */
const work: Record<WorkKey, HomePage> = {
  tasks: { label: m.nav_tasks, icon: ClipboardDocumentListOutline },
  approvals: { label: m.nav_approvals, icon: CheckBadgeOutline },
  calendar: { label: m.nav_calendar, icon: CalendarDaysOutline },
};

const workRoute = (key: WorkKey) => `/${key}` as const;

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

const page = (route: PagePath, { label, icon }: HomePage): NavItem => ({
  route,
  label,
  icon,
  lenses: [],
});

/** One section of Beranda, which has no title. */
export type HomeGroup = { id: string; label: null; items: NavItem[] };

/** Beranda for a person: the dashboard first, then the shared pages their roles work in. */
export function homeGroups(roles: readonly RoleKey[]): HomeGroup[] {
  const own = roles.some((r) => family.has(r));
  const shared = [...new Set(roles.flatMap((r) => roleWork[r]))];
  const dashboard = page("/", {
    label: own ? m.nav_home : m.shell_dashboard,
    icon: own ? HomeOutline : Squares2X2Outline,
  });
  return [
    {
      id: "home",
      label: null,
      items: [dashboard, ...shared.map((k) => page(workRoute(k), work[k]))],
    },
  ];
}

/** The name of a Beranda page other than the dashboard. */
export function homePageLabel(route: string): (() => string) | undefined {
  const shared = (Object.keys(work) as WorkKey[]).find((key) => workRoute(key) === route);
  return shared && work[shared].label;
}
