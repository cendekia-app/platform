import { m } from "@cendekia/i18n/messages";

import { accountPageLabel } from "./account-navigation";
import { findFeature } from "./catalogue";
import { homePageLabel } from "./home-navigation";
import { isHelpRoute } from "./route-access";

/**
 * A browser address as the menu spells its routes: lower case, without a trailing slash. The router matches a URL
 * whatever its case, so every spelling of a page gets the same name and the same place in the menu.
 */
export function routeOfPath(pathname: string): string {
  return pathname.toLowerCase().replace(/\/+$/, "") || "/";
}

/** The name of a page the menu lists: a catalogue page, a Beranda page or an account page. */
export function pageLabel(route: string): (() => string) | undefined {
  return findFeature(route)?.feature.label ?? homePageLabel(route) ?? accountPageLabel(route);
}

/** Fixed screen names for tabs. Person, unit and record text never enters the browser history. */
export function tabLabel(route: string, homeLabel?: () => string): string | undefined {
  if (route === "/") return (homeLabel ?? m.nav_home)();
  if (route === "/finance/savings") return m.savings_title();
  if (isHelpRoute(route)) return m.help_title();
  return pageLabel(route)?.();
}
