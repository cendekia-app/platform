import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { BrandMark } from "./brand-mark";

describe("BrandMark", () => {
  it("is one image named Cendekia, drawn in the current colour", () => {
    render(<BrandMark className="h-6" />);
    const mark = screen.getByRole("img", { name: "Cendekia" });
    expect(mark).toHaveAttribute("fill", "currentColor");
    expect(mark).toHaveClass("h-6");
  });
});
