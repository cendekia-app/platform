import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import type { FilterRule } from "~/components/data-grid/data-grid-model";
import { FilterBuilder } from "~/components/data-grid/filter-builder";

it("groups date bounds under one field name and applies the existing inclusive rule", async () => {
  const field = "Tanggal audit";
  const onChange = vi.fn<(rules: FilterRule[]) => void>();
  render(
    <FilterBuilder
      fields={[{ id: "audit-at", label: field, kind: "date" }]}
      rules={[]}
      onChange={onChange}
    />,
  );

  const trigger = screen.getByRole("button", { name: m.kit_filter() });
  trigger.focus();
  fireEvent.click(trigger);
  const panel = await screen.findByRole("dialog");
  const group = within(panel).getByRole("group", { name: field });
  const from = within(group).getByLabelText(m.kit_filter_from_of({ field }));
  const to = within(group).getByLabelText(m.kit_filter_to_of({ field }));
  fireEvent.change(from, { target: { value: "2026-12-12" } });
  fireEvent.change(to, { target: { value: "2026-12-15" } });
  fireEvent.click(within(panel).getByRole("button", { name: m.kit_filter_apply() }));

  expect(onChange).toHaveBeenCalledExactlyOnceWith([
    {
      id: "audit-at",
      field: "audit-at",
      op: "between",
      value: "2026-12-12",
      value2: "2026-12-15",
    },
  ]);
  await waitFor(() => expect(trigger).toHaveFocus());
});
