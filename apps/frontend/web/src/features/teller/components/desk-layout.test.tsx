import { formatDate } from "@cendekia/i18n";
import { render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { DeskLayout } from "./desk-layout";

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));
afterEach(() => vi.useRealTimers());

it("shows the live business date", () => {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2027-01-11T03:00:00Z") });
  const live = formatDate(new Date(), { weekday: true });
  render(<DeskLayout title="Setoran">isi</DeskLayout>);
  expect(screen.getByText(live)).toBeVisible();
});
