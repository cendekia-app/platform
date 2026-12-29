import { m } from "@cendekia/i18n/messages";
import { render, screen } from "@testing-library/react";
import { it, expect } from "vitest";

import { HandoversPage } from "./handovers-page";
it("keeps custody unavailable without a unit even for a writer", () => {
  render(<HandoversPage canAct />);
  expect(screen.getByText(m.handover_live())).toBeVisible();
  expect(screen.queryByRole("button")).toBeNull();
});
