import { act, render, screen } from "@testing-library/react";
import { toast } from "sonner";
import { describe, expect, it } from "vitest";

import { Toaster } from "./toaster";

describe("Toaster", () => {
  it("announces a toast with its title and description", async () => {
    render(<Toaster />);
    act(() => {
      toast.success("Setoran tersimpan", { description: "Saldo kelas sudah diperbarui." });
    });
    expect(await screen.findByText("Setoran tersimpan")).toBeInTheDocument();
    expect(screen.getByText("Saldo kelas sudah diperbarui.")).toBeInTheDocument();
    expect(screen.getByRole("region")).toHaveAttribute("aria-live", "polite");
  });
});
