import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Button } from "./button";

describe("Button", () => {
  it("renders an accessible button", () => {
    render(<Button>Simpan</Button>);
    expect(screen.getByRole("button", { name: "Simpan" })).toBeInTheDocument();
  });

  it("renders its child when asChild is set", () => {
    render(
      <Button asChild>
        <a href="/tabungan">Buka tabungan</a>
      </Button>,
    );
    expect(screen.getByRole("link", { name: "Buka tabungan" })).toHaveAttribute(
      "href",
      "/tabungan",
    );
  });
});
