import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { cn } from "@cendekia/ui/lib/utils";
import { UserCircleIcon } from "@phosphor-icons/react";

import { useShell } from "../hooks/use-shell";
import { roleLabel } from "../model/role-label";
import { EllipsisHorizontalMini, MoonMini, SunMini } from "./heroicons";

/**
 * The signed-in person at the bottom of the sidebar: avatar, name and the role they work in, with the theme switch in
 * its menu. The menu is exactly as wide as the profile row; folded to the rail it opens to the right.
 */
export function UserMenu({ collapsed = false }: { collapsed?: boolean }) {
  const { workspace, context, theme } = useShell();
  const name = workspace?.person ?? m.shell_account();
  const role = roleLabel(context?.access.roles ?? []);
  const dark = theme.theme === "dark";
  return (
    <Menu>
      <MenuTrigger asChild>
        <button
          type="button"
          aria-label={collapsed ? [name, role].filter(Boolean).join(", ") : undefined}
          className={cn(
            "flex items-center gap-2.5 rounded-lg p-1.5 text-left transition-colors outline-none hover:bg-canvas-hover focus-visible:outline-2 focus-visible:outline-ring data-[state=open]:bg-canvas-hover",
            !collapsed && "w-full",
          )}
        >
          <ProfileRow
            person={workspace?.person ?? null}
            name={name}
            role={role}
            collapsed={collapsed}
          />
        </button>
      </MenuTrigger>
      <MenuContent
        side={collapsed ? "right" : "top"}
        align={collapsed ? "end" : "start"}
        className={cn(
          "max-h-(--radix-dropdown-menu-content-available-height) overflow-y-auto",
          collapsed ? "w-60" : "w-(--radix-dropdown-menu-trigger-width)",
        )}
      >
        <MenuItem onSelect={theme.toggle}>
          {dark ? <SunMini /> : <MoonMini />}
          {dark ? m.shell_theme_light() : m.shell_theme_dark()}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

/** The avatar and, unless folded, the name, the role line and the menu's dots. */
function ProfileRow(props: {
  person: string | null;
  name: string;
  role: string;
  collapsed: boolean;
}) {
  const { person, name, role, collapsed } = props;
  return (
    <>
      {person ? (
        <Avatar name={person} size="md" aria-hidden />
      ) : (
        <UserCircleIcon className="size-8 text-faint-foreground" aria-hidden />
      )}
      {!collapsed && (
        <>
          <span className="min-w-0 flex-1">
            <span className="block truncate text-sm leading-tight font-medium">{name}</span>
            {role && (
              <span className="flex items-center gap-1 truncate text-xs text-muted-foreground">
                {role}
              </span>
            )}
          </span>
          <EllipsisHorizontalMini className="size-4 text-faint-foreground" />
        </>
      )}
    </>
  );
}
