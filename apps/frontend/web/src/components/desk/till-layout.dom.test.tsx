import { act, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { TillLayout } from "./till-layout";

afterEach(() => vi.unstubAllGlobals());

const unmeasured = (_: number) => {};
const till = (width?: number) => {
  let measure = unmeasured;
  if (width !== undefined)
    vi.stubGlobal(
      "ResizeObserver",
      class {
        constructor(tell: (entries: { contentRect: { width: number } }[]) => void) {
          measure = (next) => tell([{ contentRect: { width: next } }]);
        }
        observe = () => {};
        disconnect = () => {};
      },
    );
  render(
    <TillLayout
      title="Pesanan"
      about="Periksa isinya"
      open
      onOpenChange={() => {}}
      goods="barang"
      order="isi"
      bar={null}
    />,
  );
  return (next: number) => act(() => measure(next));
};

it("opens the order over the goods only where it has no pane of its own", () => {
  const measure = till(1000);
  expect(screen.queryByRole("dialog")).toBeNull();
  measure(1000);
  expect(screen.queryByRole("dialog")).toBeNull();
  measure(400);
  expect(screen.getByRole("dialog", { name: "Pesanan" })).toHaveTextContent("isi");
});
