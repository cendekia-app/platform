import { m } from "@cendekia/i18n/messages";
import { render, screen } from "@testing-library/react";
import { it, expect } from "vitest";

import { UnitsPage } from "./units-page";
it("keeps profiles unavailable without actions", () => {
  render(<UnitsPage />);
  expect(screen.getByText(m.institution_units_live())).toBeVisible();
  expect(screen.queryByRole("button")).toBeNull();
});
