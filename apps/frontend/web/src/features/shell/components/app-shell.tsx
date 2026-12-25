import { m } from "@cendekia/i18n/messages";
import { Sheet, SheetContent, SheetTitle } from "@cendekia/ui/components/sheet";
import { type ReactNode, useEffect, useRef } from "react";

import { ClassScopeProvider } from "../hooks/use-class-scope";
import { useConversation } from "../hooks/use-conversation";
import { useMediaQuery } from "../hooks/use-media-query";
import { ShellProvider, useShell } from "../hooks/use-shell";
import { AssistantSlot } from "./assistant-slot";
import { PhoneClassScope } from "./class-scope-select";
import { RouteGate } from "./route-gate";
import { ShellSidebar } from "./shell-sidebar";
import { SiteHeader } from "./site-header";

const mainId = "main-content";

/**
 * The tray shell (DESIGN.md "Layout"): the rail and the active system's sidebar sit flat on the canvas from 1024 px
 * (a sheet below it, folded to the rail on request), the header above, and the page in one rounded panel that
 * scrolls on its own. The assistant takes a column beside the page from 1280 px and floats over it below.
 */
export function AppShell({ children }: { children: ReactNode }) {
  return (
    <ShellProvider>
      <ClassScopeProvider>
        <ShellFrame>{children}</ShellFrame>
      </ClassScopeProvider>
    </ShellProvider>
  );
}

function ShellFrame({ children }: { children: ReactNode }) {
  const { sidebar, assistantOpen, setAssistantOpen, focusBeranda, finishBeranda } = useShell();
  const main = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!focusBeranda || !main.current) return;
    const target = main.current.querySelector("h1") ?? main.current;
    target.tabIndex = -1;
    target.focus({ preventScroll: true });
    finishBeranda();
  }, [focusBeranda, finishBeranda]);
  const wide = useMediaQuery("(min-width: 1280px)");
  // The conversation lives here, above both places the panel can sit, so crossing 1280 px keeps it.
  const conversation = useConversation();
  const panel = (
    <AssistantSlot onClose={() => setAssistantOpen(false)} conversation={conversation} />
  );

  return (
    <div className="relative flex h-dvh overflow-hidden bg-canvas text-foreground">
      <button
        type="button"
        onClick={() => document.getElementById(mainId)?.focus()}
        className="sr-only z-50 rounded-md bg-card px-3 py-2 text-sm font-medium shadow-pop focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        {m.shell_skip_to_content()}
      </button>
      <ShellSidebar className="hidden lg:flex" collapsed={sidebar.collapsed} desktop />
      <div className="flex min-w-0 flex-1 flex-col">
        <SiteHeader />
        <div className="flex min-h-0 flex-1 gap-2 sm:pr-2 sm:pb-2">
          {/* The shadow sits on the wrapper because the rounded clip on the scroller would cut it off. */}
          <div className="flex min-w-0 flex-1 bg-page shadow-panel sm:rounded-2xl">
            <main
              id={mainId}
              ref={main}
              tabIndex={-1}
              className="relative flex min-w-0 flex-1 flex-col overflow-y-auto overscroll-contain bg-page outline-none sm:rounded-2xl sm:[clip-path:inset(0_round_var(--radius-2xl))]"
            >
              <PhoneClassScope />
              <div className="flex flex-1 flex-col p-4 sm:p-6">
                <RouteGate>{children}</RouteGate>
              </div>
            </main>
          </div>
          {assistantOpen && wide && (
            <aside
              aria-label={m.shell_assistant()}
              className="w-assistant shrink-0 overflow-hidden rounded-2xl bg-page shadow-panel"
            >
              {panel}
            </aside>
          )}
        </div>
      </div>
      {/* Below 1280 px the assistant floats over the page instead of taking a column. */}
      <Sheet open={assistantOpen && !wide} onOpenChange={setAssistantOpen}>
        <SheetContent aria-describedby={undefined} className="bg-canvas md:w-assistant">
          <SheetTitle className="sr-only">{m.shell_assistant()}</SheetTitle>
          {panel}
        </SheetContent>
      </Sheet>
    </div>
  );
}
