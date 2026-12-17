import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { Toolbar } from "./toolbar";

function SearchFixture({ report }: { report: (value: string) => void }) {
  const [search, setSearch] = useState("");
  return (
    <Toolbar
      search={search}
      onSearch={(value) => {
        setSearch(value);
        report(value);
      }}
    />
  );
}

function typing() {
  const report = vi.fn<(value: string) => void>();
  render(<SearchFixture report={report} />);
  const search = screen.getByRole("textbox", { name: m.toolbar_search() });
  fireEvent.change(search, { target: { value: "a" } });
  const clear = screen.getByRole("button", { name: m.toolbar_search_clear() });
  expect(report).toHaveBeenCalledExactlyOnceWith("a");
  return { report, search, clear };
}

describe("Toolbar search", () => {
  it("leaves focus outside an unavailable or empty search", () => {
    const { rerender } = render(
      <>
        <button type="button">Other control</button>
        <Toolbar />
      </>,
    );
    const other = screen.getByRole("button", { name: "Other control" });
    other.focus();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
    rerender(
      <>
        <button type="button">Other control</button>
        <Toolbar search="" onSearch={vi.fn<(value: string) => void>()} />
      </>,
    );
    expect(screen.getByRole("textbox")).toHaveValue("");
    expect(
      screen.queryByRole("button", { name: m.toolbar_search_clear() }),
    ).not.toBeInTheDocument();
    expect(other).toHaveFocus();
  });

  it("restores focus to the same input when a non-pointer click removes the clear button", () => {
    const { report, search, clear } = typing();
    clear.focus();
    expect(clear).toHaveFocus();
    fireEvent.click(clear, { detail: 0 });
    expect(clear).not.toBeInTheDocument();
    expect(search).toHaveValue("");
    expect(report.mock.calls).toEqual([["a"], [""]]);
    expect(search).toHaveFocus();
  });

  it("clears through the callback while letting pointer activation keep its default focus behavior", () => {
    const { report, search, clear } = typing();
    clear.focus();
    fireEvent.click(clear, { detail: 1 });
    expect(clear).not.toBeInTheDocument();
    expect(search).toHaveValue("");
    expect(report.mock.calls).toEqual([["a"], [""]]);
    expect(search).not.toHaveFocus();
  });

  it("renders segmented status tabs when status is provided", () => {
    const onChange = vi.fn<(value: "active" | "archived") => void>();
    render(
      <Toolbar
        status={{
          value: "active",
          onChange,
          label: "Status data",
          options: [
            { value: "active", label: "Aktif", count: 12 },
            { value: "archived", label: "Arsip", count: 2 },
          ],
        }}
      />,
    );
    const archivedTab = screen.getByRole("tab", { name: /Arsip/ });
    fireEvent.click(archivedTab);
    expect(onChange).toHaveBeenCalledExactlyOnceWith("archived");
  });
});
