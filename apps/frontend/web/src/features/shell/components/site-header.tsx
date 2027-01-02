import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { useFormatForDisplay } from "@tanstack/react-hotkeys";

import { useShell } from "../hooks/use-shell";
import { AssistantButton } from "./assistant-button";
import { ClassScopeSelect } from "./class-scope-select";
import { CommandPalette } from "./command-palette";
import { MoonMini, SunMini } from "./heroicons";
import { LensSwitcher } from "./lens-switcher";
import { MobileNav } from "./mobile-nav";
import { Notifications } from "./notifications";
import { WorkspaceSwitcher } from "./workspace-switcher";

/** Panel-left glyph: a rounded frame with a rail on the left, as in the prototype. */
function SidebarIcon() {
  return (
    <svg
      viewBox="0 0 20 20"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.5}
      className="size-4.5"
      aria-hidden
    >
      <rect x="2.75" y="3.75" width="14.5" height="12.5" rx="2.5" />
      <path d="M7.75 3.75v12.5" />
    </svg>
  );
}

/**
 * The flat top bar: the menu (below 1024 px) or the sidebar fold, the workspace and the page's lens on the left;
 * search, the theme, the bell and the assistant on the right. No page name. The right side never shrinks; on a
 * narrow phone tighten the gaps and side padding to keep the unit name visible at 360px.
 * Wrap below the densest phone row's width: 19.625rem for pads, gaps and controls (including the lens),
 * plus the assistant's 2px border. 19.75rem includes that border at standard and enlarged root sizes.
 */
export function SiteHeader() {
  const { sidebar, theme, setAssistantOpen } = useShell();
  const format = useFormatForDisplay();
  const fold = sidebar.collapsed ? m.shell_expand_sidebar() : m.shell_collapse_sidebar();
  const dark = theme.theme === "dark";
  return (
    <div className="@container/header min-w-0 shrink-0">
      <header className="flex h-header items-center gap-1 px-3 sm:gap-2 sm:pr-4 lg:pl-2 @max-sm/header:gap-0.5 @max-sm/header:px-1 @max-[19.75rem]/header:h-auto @max-[19.75rem]/header:min-h-header @max-[19.75rem]/header:flex-wrap @max-[19.75rem]/header:py-1 @max-[19.75rem]/header:pointer-coarse:[&_button]:min-h-11 @max-[19.75rem]/header:pointer-coarse:[&_button]:min-w-11 @max-[14rem]/header:pointer-coarse:[&_button]:min-h-8 @max-[14rem]/header:pointer-coarse:[&_button]:min-w-8 @max-[19.75rem]/header:pointer-coarse:[&>button]:after:h-full @max-[19.75rem]/header:pointer-coarse:[&>button]:after:min-w-full @max-[19.75rem]/header:[&>nav]:basis-1/2">
        <MobileNav />
        <Tooltip content={fold} shortcut={format("Mod+B")} side="bottom">
          <Button
            variant="ghost"
            size="icon"
            className="hidden lg:inline-flex"
            data-desktop-sidebar-toggle=""
            onClick={sidebar.toggle}
            aria-label={fold}
            aria-keyshortcuts="Control+B Meta+B"
          >
            <SidebarIcon />
          </Button>
        </Tooltip>
        <span className="mr-1 hidden h-5 w-px bg-border lg:block" aria-hidden />
        <WorkspaceSwitcher />
        <LensSwitcher />
        <ClassScopeSelect />

        <div className="flex-1 @max-[19.75rem]/header:hidden" />

        <div className="flex shrink-0 items-center gap-0.5 @max-[19.75rem]/header:ml-auto pointer-coarse:mr-1.5 @max-[19.75rem]/header:[&>button]:size-8 @max-[19.75rem]/header:[&>button]:after:inset-0 @max-[19.75rem]/header:[&>button]:after:translate-x-0">
          <CommandPalette />
          <Tooltip content={dark ? m.shell_theme_light() : m.shell_theme_dark()} side="bottom">
            <Button
              variant="ghost"
              size="icon"
              // The coarse target fills the rounded corners and stays clear of the bell.
              className="pointer-coarse:me-1.5 pointer-coarse:size-11 pointer-coarse:after:top-0 pointer-coarse:after:h-full pointer-coarse:after:min-w-full pointer-coarse:after:translate-y-0"
              onClick={theme.toggle}
              aria-label={dark ? m.shell_to_light() : m.shell_to_dark()}
            >
              {dark ? <SunMini /> : <MoonMini />}
            </Button>
          </Tooltip>
          <Notifications />
        </div>
        <span className="mx-1.5 hidden h-5 w-px bg-border sm:block" aria-hidden />
        <div className="flex shrink-0 items-center pointer-coarse:[&>button]:h-11 pointer-coarse:[&>button]:min-w-11 pointer-coarse:[&>button]:justify-center">
          <AssistantButton onClick={() => setAssistantOpen(true)} />
        </div>
      </header>
    </div>
  );
}
