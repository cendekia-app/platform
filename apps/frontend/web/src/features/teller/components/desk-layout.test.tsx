import { formatDate } from "@cendekia/i18n";
import { render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { DeskLayout } from "./desk-layout";

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));
afterEach(() => vi.useRealTimers());

it("shows the live business date on the live desk and the fixed one only on sample data", () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2027-01-11T03:00:00Z") });
  const live = formatDate(new Date(), { weekday: true });
  const { unmount } = render(<DeskLayout title="Setoran">isi</DeskLayout>);
  expect(screen.getByText(live)).toBeVisible();
  unmount();
  render(
    <DeskLayout title="Setoran" sample>
      isi
    </DeskLayout>,
  );
  expect(screen.queryByText(live)).toBeNull();
  expect(screen.getByText(formatDate(new Date("2026-11-09"), { weekday: true }))).toBeVisible();
});
