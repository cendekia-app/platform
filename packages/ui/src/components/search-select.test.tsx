import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { SearchSelect } from "./search-select";

afterEach(() => {
  vi.restoreAllMocks();
});

it("lists everything again when it is reopened before it finished closing", () => {
  // jsdom runs no animation, so the closing one is only announced: the popover then stays until it ends.
  const real = window.getComputedStyle.bind(window);
  vi.spyOn(window, "getComputedStyle").mockImplementation((element, pseudo) => {
    const style = real(element, pseudo);
    Object.defineProperty(style, "animationName", {
      get: () => element.getAttribute("data-state") ?? "none",
      configurable: true,
    });
    return style;
  });
  render(
    <SearchSelect
      aria-label="Murid"
      options={[
        { value: "1", label: "Galih" },
        { value: "2", label: "Jihan" },
      ]}
    />,
  );
  const trigger = screen.getByRole("button");
  fireEvent.click(trigger);
  fireEvent.change(screen.getByRole("combobox"), { target: { value: "Jihan" } });
  expect(screen.queryByRole("option", { name: "Galih" })).toBeNull();
  fireEvent.click(screen.getByRole("option", { name: "Jihan" }));
  expect(screen.getByRole("combobox")).toHaveValue("Jihan");
  fireEvent.click(trigger);
  expect(screen.getByRole("combobox")).toHaveValue("");
  expect(screen.getByRole("option", { name: "Galih" })).toBeInTheDocument();
});
