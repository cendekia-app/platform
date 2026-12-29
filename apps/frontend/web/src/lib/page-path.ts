import type { FileRoutesByTo } from "~/app/route-tree.gen";

/** The address of a page that exists. Menus and links take this type, so none can lead to a page nobody built. */
export type PagePath = Exclude<keyof FileRoutesByTo, `${string}$${string}`>;

/** A page with the search of the current one, so the chosen school stays. */
export const pageDestination = (path: PagePath) => ({ to: path, search: true }) as const;
