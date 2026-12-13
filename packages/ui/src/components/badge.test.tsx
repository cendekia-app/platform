import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Badge, Count } from "./badge";

describe("Badge", () => {
  it("carries its status as text, not colour alone", () => {
    render(
      <p>
        Setoran 12 <Badge tone="danger">Selisih</Badge>
      </p>,
    );
    expect(screen.getByText("Selisih")).toBeVisible();
    expect(screen.getByRole("paragraph")).toHaveTextContent("Setoran 12 Selisih");
  });

  it.each([
    ["neutral", "bg-muted", "text-foreground"],
    ["success", "bg-success-soft", "text-success-ink"],
    ["warning", "bg-warning-soft", "text-warning-ink"],
    ["danger", "bg-destructive-soft", "text-destructive-ink"],
  ] as const)("uses the soft fill and ink text of the %s tone", (tone, fill, ink) => {
    render(<Badge tone={tone}>Status</Badge>);
    expect(screen.getByText("Status")).toHaveClass(fill, ink);
  });

  it("is not focusable or pressable", () => {
    render(<Badge tone="success">Cocok</Badge>);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
    expect(screen.getByText("Cocok")).not.toHaveAttribute("tabindex");
  });

  it("forwards native attributes", () => {
    render(
      <Badge tone="warning" title="Menunggu persetujuan bendahara">
        Menunggu
      </Badge>,
    );
    expect(screen.getByText("Menunggu")).toHaveAttribute("title", "Menunggu persetujuan bendahara");
  });
});

describe("Count", () => {
  it.each([
    [{}, "text-muted-foreground"],
    [{ active: true }, "text-foreground"],
    [{ urgent: true }, "bg-tone-orange"],
  ])("with %j shows its number in %s", (props, cls) => {
    render(<Count {...props}>4</Count>);
    expect(screen.getByText("4")).toHaveClass(cls);
  });

  it("writes an urgent number in dark ink on the orange fill, which reads at 4.5:1 in both themes", () => {
    render(<Count urgent>4</Count>);
    expect(screen.getByText("4")).toHaveClass("bg-tone-orange", "text-ink");
    expect(screen.getByText("4")).not.toHaveClass("text-white");
  });
});
