import { render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { ListState } from "./directory-card";

const query = { isError: false, error: null, data: ["Galih"], refetch: vi.fn<() => void>() };

it("shows the rows when a screen says with false that nothing is empty", () => {
  render(
    <ListState query={query} empty={false}>
      {(rows) => <p>{rows}</p>}
    </ListState>,
  );
  expect(screen.getByText("Galih")).toBeVisible();
});
