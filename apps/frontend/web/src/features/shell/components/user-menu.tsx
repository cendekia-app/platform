import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { DotsThreeIcon, MoonIcon, SunIcon, UserCircleIcon } from "@phosphor-icons/react";

import { useShell } from "../hooks/use-shell";

/** The signed-in person at the bottom of the sidebar, with the theme switch. */
export function UserMenu() {
  const { workspace, theme } = useShell();
  const name = workspace?.person ?? null;
  const dark = theme.theme === "dark";
  return (
    <Menu>
      <MenuTrigger asChild>
        <button
          type="button"
          className="flex w-full items-center gap-2.5 rounded-md p-1.5 text-left transition-control outline-none hover:bg-canvas-hover focus-visible:outline-2 focus-visible:outline-ring data-[state=open]:bg-canvas-hover"
        >
          {name ? (
            <Avatar name={name} aria-hidden />
          ) : (
            <UserCircleIcon className="size-8 text-faint-foreground" aria-hidden />
          )}
          <span className="min-w-0 flex-1 truncate text-sm font-medium">
            {name ?? m.shell_account()}
          </span>
          <DotsThreeIcon className="size-4 text-faint-foreground" aria-hidden />
        </button>
      </MenuTrigger>
      <MenuContent side="top" className="w-(--radix-dropdown-menu-trigger-width)">
        <MenuItem onSelect={theme.toggle}>
          {dark ? <SunIcon aria-hidden /> : <MoonIcon aria-hidden />}
          {dark ? m.shell_theme_light() : m.shell_theme_dark()}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}
