import { Button } from "@cendekia/ui/components/button";
import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { StatusScreen } from "./status-screen";

const title = "Halaman belum bisa dibuka";
const description = "Gunakan salah satu tindakan di bawah ini.";

function showStatus() {
  render(
    <StatusScreen code="404" title={title} description={description}>
      <Button>Kembali</Button>
      <Button variant="primary">Ke Beranda</Button>
    </StatusScreen>,
  );
  return screen.getByRole("region", { name: title });
}

describe("StatusScreen", () => {
  it("focuses its heading and relates the description", () => {
    const status = within(showStatus());
    const heading = status.getByRole("heading", { name: title, level: 1 });
    expect(heading).toHaveFocus();
    expect(heading).toHaveAccessibleDescription(description);
    expect(status.getByText("404")).toBeVisible();
  });

  it("keeps the decorative dot field out of accessibility and pointer hit testing", () => {
    const status = showStatus();
    expect(status).toHaveClass("relative", "isolate");
    expect(status).not.toHaveClass("overflow-hidden");
    const dots = status.querySelector(".bg-status-field");
    expect(dots).toHaveAttribute("aria-hidden", "true");
    expect(dots).toHaveClass("pointer-events-none", "-z-10");
  });

  it("keeps the secondary-first DOM order when actions stack on a phone", () => {
    const [secondary, primary] = within(showStatus()).getAllByRole("button");
    expect(secondary).toHaveAccessibleName("Kembali");
    expect(primary).toHaveAccessibleName("Ke Beranda");
    expect(secondary?.parentElement).toBe(primary?.parentElement);
    expect(secondary?.parentElement).toHaveClass("flex-col", "sm:flex-row");
    expect(secondary?.parentElement).not.toHaveClass("flex-col-reverse");
  });
});
