import { m } from "@cendekia/i18n/messages";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { NotificationBell } from "./notification-bell";

describe("NotificationBell", () => {
  it("spells the unread count at the 12 px caption floor and names it in full", () => {
    render(<NotificationBell unread={120} />);
    const bell = screen.getByRole("button", { name: m.shell_notifications_unread({ count: 120 }) });
    const count = screen.getByText("99+");
    expect(bell).toContainElement(count);
    expect(count).toHaveClass("text-xs");
  });

  it("shows no badge with nothing unread", () => {
    render(<NotificationBell unread={0} />);
    expect(screen.getByRole("button", { name: m.shell_notifications() })).toHaveTextContent("");
  });
});
