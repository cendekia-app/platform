import { accountPageLabel } from "./account-navigation";
import { findFeature } from "./catalogue";
import { homePageLabel } from "./home-navigation";

/**
 * A browser address as the menu spells its routes: lower case, without a trailing slash. The router matches a URL
 * whatever its case, so every spelling of a page gets the same name and the same place in the menu.
 */
export function routeOfPath(pathname: string): string {
  return pathname.toLowerCase().replace(/\/+$/, "") || "/";
}

/**
 * The name of a page the menu lists, whether or not it is built yet: a catalogue page, a Beranda page or an account
 * page. Undefined for
 * any other address, which is not found.
 */
export function pageLabel(route: string): (() => string) | undefined {
  return findFeature(route)?.feature.label ?? homePageLabel(route) ?? accountPageLabel(route);
}

/** True when the menu lists the page at `pathname`, so the address opens rather than being not found. */
export function isListedPath(pathname: string): boolean {
  return pageLabel(routeOfPath(pathname)) !== undefined;
}
