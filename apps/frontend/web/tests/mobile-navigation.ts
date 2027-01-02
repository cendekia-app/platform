import { onTestFinished, vi } from "vitest";

import { desktopSidebarQuery } from "~/features/shell/model/sidebar-presentation";

export function useMobileNavigation() {
  const media = window.matchMedia.bind(window);
  const viewport = vi
    .spyOn(window, "matchMedia")
    .mockImplementation((query) => media(query === desktopSidebarQuery ? "not all" : query));
  onTestFinished(() => viewport.mockRestore());
}
