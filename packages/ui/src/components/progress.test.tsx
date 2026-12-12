import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Progress } from "./progress";

describe("Progress", () => {
  it("is a named progress bar that reports its value out of 100", () => {
    render(<Progress aria-label="Tagihan lunas" value={64} />);
    const bar = screen.getByRole("progressbar", { name: "Tagihan lunas" });
    expect(bar).toHaveAttribute("value", "64");
    expect(bar).toHaveAttribute("max", "100");
  });

  it("takes its name from a visible label", () => {
    render(
      <>
        <span id="kuota">Kuota siswa</span>
        <Progress aria-labelledby="kuota" value={3} max={10} />
      </>,
    );
    expect(screen.getByRole("progressbar", { name: "Kuota siswa" })).toHaveAttribute("max", "10");
  });

  it("reads as busy with no value while the amount is unknown", () => {
    render(<Progress aria-label="Mengunggah berkas" />);
    expect(screen.getByRole("progressbar", { name: "Mengunggah berkas" })).not.toHaveAttribute(
      "value",
    );
  });
});
