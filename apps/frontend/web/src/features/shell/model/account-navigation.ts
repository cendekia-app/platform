import { m } from "@cendekia/i18n/messages";
import { BellIcon, KeyIcon, PaintBrushIcon, UserCircleIcon } from "@phosphor-icons/react";

import type { NavGroup, NavItem } from "./navigation";

/** Everyone's own account, one page per concern, as the prototype lists it under Pengaturan › Akun. */
const pages: readonly NavItem[] = [
  { route: "/my-account/profile", label: m.nav_profile, icon: UserCircleIcon, lenses: [] },
  { route: "/my-account/security", label: m.nav_security, icon: KeyIcon, lenses: [] },
  { route: "/my-account/notifications", label: m.nav_my_notifications, icon: BellIcon, lenses: [] },
  { route: "/my-account/appearance", label: m.nav_appearance, icon: PaintBrushIcon, lenses: [] },
];

/**
 * The person's own account group, a fresh copy for each navigation so nothing shared is mutated. Every role, guardians
 * and students included, reaches it first under Pengaturan, so settings live in one place in the multi-level sidebar.
 */
export function accountGroup(): NavGroup {
  return {
    id: "my-account",
    label: m.nav_account,
    items: pages.map((p) => ({ ...p, lenses: [] })),
  };
}

/** The name of an account page, for a page that is not built yet. */
export function accountPageLabel(route: string): (() => string) | undefined {
  return pages.find((p) => p.route === route)?.label;
}
