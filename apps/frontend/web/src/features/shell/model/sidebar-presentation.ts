/** Match the shell's Tailwind lg breakpoint and its visible mobile navigation trigger. */
export const desktopSidebarQuery = "(min-width: 1024px)";

export function focusMobileMenuOpener(document: Document) {
  document
    .querySelector<HTMLButtonElement>("[data-mobile-nav-opener]")
    ?.focus({ preventScroll: true });
}
