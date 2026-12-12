import { CommandPalette } from "./command-palette";
import { LensSwitcher } from "./lens-switcher";
import { MobileNav } from "./mobile-nav";
import { WorkspaceSwitcher } from "./workspace-switcher";

/** The flat top bar: the workspace scope and the page's lens on the left, search on the right; no page name. */
export function SiteHeader() {
  return (
    <header className="flex h-header shrink-0 items-center gap-1 px-2 sm:gap-2 sm:px-3 lg:pl-2">
      <MobileNav />
      <WorkspaceSwitcher />
      <LensSwitcher />
      <div className="flex-1" />
      <CommandPalette />
    </header>
  );
}
