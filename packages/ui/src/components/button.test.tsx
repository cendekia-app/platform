import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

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

  it("defaults to a plain button so it never submits a form by accident", () => {
    render(<Button>Batal</Button>);
    expect(screen.getByRole("button", { name: "Batal" })).toHaveAttribute("type", "button");
  });

  it("keeps the label for its width and ignores presses while loading", () => {
    const onClick = vi.fn<() => void>();
    render(
      <Button loading onClick={onClick}>
        Catat setoran
      </Button>,
    );
    const button = screen.getByRole("button", { name: "Catat setoran" });
    expect(button).toHaveAttribute("aria-busy", "true");
    fireEvent.click(button);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("passes presses through once it stops loading", () => {
    const onClick = vi.fn<() => void>();
    render(<Button onClick={onClick}>Catat setoran</Button>);
    fireEvent.click(screen.getByRole("button", { name: "Catat setoran" }));
    expect(onClick).toHaveBeenCalledOnce();
  });
});
