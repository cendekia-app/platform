import { m } from "@cendekia/i18n/messages";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { cn } from "@cendekia/ui/lib/utils";
import { GearSixIcon, QuestionIcon, UserCircleIcon, UsersIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { hasChildren } from "~/api/my-children";
import { env } from "~/lib/env";
import { portalHome } from "~/lib/portal-paths";
import { forgetWorkspace } from "~/lib/workspace-choice";

import { useIsReleased, useReadPermission } from "../hooks/use-can-act";
import { useShell } from "../hooks/use-shell";
import { routeOfPath } from "../model/page-label";
import { roleLabel } from "../model/role-label";
import { isHelpRoute } from "../model/route-access";
import { desktopSidebarQuery, focusMobileMenuOpener } from "../model/sidebar-presentation";
import { EllipsisHorizontalMini, MoonMini, SunMini } from "./heroicons";
import { PersonAvatar } from "./person-avatar";

/** Close an open portaled desktop menu when the breakpoint hides its owner. */
function useBreakpointDismissal(desktop?: boolean) {
  const [open, setOpen] = useState(false);
  const breakpointClose = useRef(false);

  useEffect(() => {
    if (!desktop || !open) return undefined;
    const media = window.matchMedia?.(desktopSidebarQuery);
    if (!media) return undefined;
    const closeWhenNarrow = () => {
      if (media.matches) return;
      breakpointClose.current = true;
      setOpen(false);
    };
    media.addEventListener("change", closeWhenNarrow);
    closeWhenNarrow();
    return () => media.removeEventListener("change", closeWhenNarrow);
  }, [desktop, open]);

  const restoreBreakpointFocus = (event: Event) => {
    if (!breakpointClose.current) return;
    breakpointClose.current = false;
    const focusLost = document.activeElement === document.body;
    // Allow Radix to restore the profile trigger only if it is visible and focus was lost.
    if (focusLost && window.matchMedia?.(desktopSidebarQuery).matches) return;
    event.preventDefault();
    if (focusLost) focusMobileMenuOpener(document);
  };

  return { open, setOpen, restoreBreakpointFocus };
}

/**
 * The signed-in person at the bottom of the sidebar: avatar, name and the role they work in, with their account
 * settings and the theme switch in its menu. The menu is exactly as wide as the profile row; folded to the rail it opens
 * to the right. `onNavigate` lets the mobile sheet close when the menu opens a page.
 */
export function UserMenu(props: {
  collapsed?: boolean;
  desktop?: boolean;
  onNavigate?: () => void;
}) {
  const { collapsed = false, desktop, onNavigate } = props;
  const { workspace, context, theme } = useShell();
  const navigate = useNavigate();
  const name = workspace?.person ?? m.shell_account();
  const role = roleLabel(context?.access.roles ?? []);
  const { open, setOpen, restoreBreakpointFocus } = useBreakpointDismissal(desktop);

  return (
    <Menu open={open} onOpenChange={setOpen}>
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
        onCloseAutoFocus={restoreBreakpointFocus}
        side={collapsed ? "right" : "top"}
        align={collapsed ? "end" : "start"}
        className={cn(
          "max-h-(--radix-dropdown-menu-content-available-height) overflow-y-auto",
          collapsed ? "w-60" : "w-(--radix-dropdown-menu-trigger-width)",
        )}
      >
        <MenuItem
          onSelect={() => {
            onNavigate?.();
            void navigate({ to: "/my-account/profile", search: true });
          }}
        >
          <GearSixIcon aria-hidden />
          {m.shell_account_settings()}
        </MenuItem>
        <HelpItem onNavigate={onNavigate} />
        {open && <ChildrenItem />}
        <ThemeItem dark={theme.theme === "dark"} toggle={theme.toggle} />
        <ExitItem accountId={workspace?.accountId} />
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
        <PersonAvatar name={person} />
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

/** Help opens with the way back to the page in view, where the person may be in the middle of something. */
function HelpItem({ onNavigate }: { onNavigate: (() => void) | undefined }) {
  const guides = useIsReleased("billing.help_guides");
  const questions = useIsReleased("billing.support_questions");
  const reads = useReadPermission("billing.support_question.read");
  const navigate = useNavigate();
  const router = useRouter();
  if (!guides && !(questions && reads)) return null;
  return (
    <MenuItem
      onSelect={() => {
        onNavigate?.();
        const { pathname, href } = router.state.location;
        void navigate({
          to: "/help",
          search: ({ unit, from }: { unit?: string; from?: string }) => ({
            unit,
            from: isHelpRoute(routeOfPath(pathname)) ? from : href,
          }),
        });
      }}
    >
      <QuestionIcon aria-hidden />
      {m.help_title()}
    </MenuItem>
  );
}

/** The way to their own children for staff who are also guardians: a full load, so no staff data goes along. */
function ChildrenItem() {
  const { data } = useQuery({ ...hasChildren, retry: false });
  return (
    data && (
      <MenuItem onSelect={() => window.location.assign(portalHome)}>
        <UsersIcon aria-hidden />
        {m.my_children()}
      </MenuItem>
    )
  );
}

function ThemeItem({ dark, toggle }: { dark: boolean; toggle: () => void }) {
  return (
    <MenuItem onSelect={toggle}>
      {dark ? <SunMini /> : <MoonMini />}
      {dark ? m.shell_theme_light() : m.shell_theme_dark()}
    </MenuItem>
  );
}

function ExitItem({ accountId }: { accountId: string | undefined }) {
  if (!env.VITE_CLERK_PUBLISHABLE_KEY || env.VITE_API_MOCK) return null;
  return (
    <MenuItem
      onSelect={() => {
        forgetWorkspace(accountId);
        window.location.assign("/signed-out");
      }}
    >
      {m.entry_exit()}
    </MenuItem>
  );
}
