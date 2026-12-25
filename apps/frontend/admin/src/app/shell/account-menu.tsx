import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowRightStartOnRectangleIcon,
  ChevronUpDownIcon,
  ShieldCheckIcon,
} from "@heroicons/react/24/outline";

import { useAccount } from "../session/account";

/** Who is signed in, at the foot of the menu as in the school app, with their security settings and the way out. */
export function AccountMenu({ collapsed }: { collapsed: boolean }) {
  const account = useAccount();
  if (!account) return null;
  const { name, email, manage, leave } = account;
  return (
    <Menu>
      <MenuTrigger asChild>
        <button
          type="button"
          aria-label={collapsed ? name : undefined}
          className={cn(
            "mx-3 flex items-center gap-2.5 rounded-lg p-1.5 text-left transition-colors outline-none hover:bg-canvas-hover focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-canvas-hover pointer-coarse:min-h-11",
            collapsed && "justify-center",
          )}
        >
          <Avatar name={name} variant="initials" />
          {!collapsed && (
            <>
              <span className="grid min-w-0 flex-1">
                <span className="truncate text-sm font-medium">{name}</span>
                {email !== name && (
                  <span className="truncate text-xs text-faint-foreground">{email}</span>
                )}
              </span>
              <ChevronUpDownIcon aria-hidden className="size-4 shrink-0 text-faint-foreground" />
            </>
          )}
        </button>
      </MenuTrigger>
      <MenuContent
        side={collapsed ? "right" : "top"}
        align={collapsed ? "end" : "start"}
        className={collapsed ? "w-56" : "w-(--radix-dropdown-menu-trigger-width)"}
      >
        <MenuItem onSelect={manage}>
          <ShieldCheckIcon aria-hidden />
          {m.nav_security()}
        </MenuItem>
        <MenuItem onSelect={leave}>
          <ArrowRightStartOnRectangleIcon aria-hidden />
          {m.entry_exit()}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}
