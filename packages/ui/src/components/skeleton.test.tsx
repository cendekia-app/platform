import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Skeleton, SkeletonGroup } from "./skeleton";

describe("Skeleton", () => {
  it("announces one loading status for the whole group and hides the shapes", () => {
    render(
      <SkeletonGroup>
        <Skeleton className="h-4 w-40" />
        <Skeleton className="h-3 w-24" />
      </SkeletonGroup>,
    );
    const status = screen.getByRole("status", { name: "Memuat" });
    expect(status).toHaveAttribute("aria-busy", "true");
    expect(status.querySelectorAll('[data-slot="skeleton"][aria-hidden="true"]')).toHaveLength(2);
  });

  it("takes a label that names what is loading", () => {
    render(<SkeletonGroup label="Memuat daftar setoran" />);
    expect(screen.getByRole("status", { name: "Memuat daftar setoran" })).toBeInTheDocument();
  });
});
