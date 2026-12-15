import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Separator } from "./separator";

describe("Separator", () => {
  it("is hidden from assistive technology by default", () => {
    render(<Separator />);
    expect(screen.queryByRole("separator")).not.toBeInTheDocument();
  });

  it("exposes its orientation when it separates real content", () => {
    render(<Separator decorative={false} orientation="vertical" />);
    expect(screen.getByRole("separator")).toHaveAttribute("aria-orientation", "vertical");
  });
});
