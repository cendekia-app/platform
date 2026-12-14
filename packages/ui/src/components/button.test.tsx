import { fireEvent, render, screen } from "@testing-library/react";
import type { FormEvent } from "react";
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

  it("forwards an explicit type to its child when asChild is set", () => {
    render(
      <Button asChild type="button">
        <button>Tambah baris</button>
      </Button>,
    );
    expect(screen.getByRole("button", { name: "Tambah baris" })).toHaveAttribute("type", "button");
  });

  it("ignores presses on its child while loading when asChild is set", () => {
    const onClick = vi.fn<() => void>();
    const onChildClick = vi.fn<() => void>();
    const { rerender } = render(
      <Button asChild loading onClick={onClick}>
        <a href="/tabungan" onClick={onChildClick}>
          Buka tabungan
        </a>
      </Button>,
    );
    const link = screen.getByRole("link", { name: "Buka tabungan" });
    expect(link).toHaveAttribute("aria-busy", "true");
    expect(fireEvent.click(link)).toBe(false);
    expect(onClick).not.toHaveBeenCalled();
    expect(onChildClick).not.toHaveBeenCalled();

    rerender(
      <Button asChild onClick={onClick}>
        <a href="/tabungan" onClick={onChildClick}>
          Buka tabungan
        </a>
      </Button>,
    );
    fireEvent.click(link);
    expect(onChildClick).toHaveBeenCalledOnce();
    expect(onClick).toHaveBeenCalledOnce();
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

  it("does not submit its form while loading", () => {
    const onSubmit = vi.fn<() => void>();
    const submit = (event: FormEvent) => {
      event.preventDefault();
      onSubmit();
    };
    const { rerender } = render(
      <form onSubmit={submit}>
        <Button type="submit" loading>
          Catat setoran
        </Button>
      </form>,
    );
    const button = screen.getByRole("button", { name: "Catat setoran" });
    expect(button).toHaveAttribute("aria-disabled", "true");
    fireEvent.click(button);
    expect(onSubmit).not.toHaveBeenCalled();

    rerender(
      <form onSubmit={submit}>
        <Button type="submit">Catat setoran</Button>
      </form>,
    );
    fireEvent.click(button);
    expect(onSubmit).toHaveBeenCalledOnce();
  });

  it("passes presses through once it stops loading", () => {
    const onClick = vi.fn<() => void>();
    render(<Button onClick={onClick}>Catat setoran</Button>);
    fireEvent.click(screen.getByRole("button", { name: "Catat setoran" }));
    expect(onClick).toHaveBeenCalledOnce();
  });
});
