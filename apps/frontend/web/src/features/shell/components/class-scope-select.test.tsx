import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { ScopeSelect } from "./class-scope-select";

const options = [
  { value: "all", label: "Semua kelas" },
  { value: "c-7a", label: "Kelas 7A", group: "Kelas 7" },
];
const scope = {
  kind: "class" as const,
  options,
  selected: "all",
  setSelected: vi.fn<(value: string) => void>(),
};

describe("ScopeSelect", () => {
  it("is a combobox named Pilih kelas when there is something to choose", () => {
    render(<ScopeSelect scope={{ ...scope, showSelector: true }} />);
    expect(screen.getByRole("combobox", { name: "Pilih kelas" })).toHaveTextContent("Semua kelas");
  });

  it("is named Pilih anak for children", () => {
    render(<ScopeSelect scope={{ ...scope, kind: "child", showSelector: true }} />);
    expect(screen.getByRole("combobox", { name: "Pilih anak" })).toBeInTheDocument();
  });

  it("is absent, not disabled, when there is nothing to choose", () => {
    const { container } = render(<ScopeSelect scope={{ ...scope, showSelector: false }} />);
    expect(container).toBeEmptyDOMElement();
  });
});
