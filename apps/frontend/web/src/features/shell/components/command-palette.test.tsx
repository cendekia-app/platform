import { m } from "@cendekia/i18n/messages";
import { Dialog } from "@cendekia/ui/components/dialog";
import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { reporter } from "~/lib/reporter";

import { SearchSlot } from "./command-palette";

const Search = () => <p>Cari halaman</p>;

/** Something else in the shell that holds state in memory, like the unconfirmed deposits. */
function Held() {
  const [text, setText] = useState("");
  return <input aria-label="held" value={text} onChange={(e) => setText(e.target.value)} />;
}

describe("SearchSlot", () => {
  it("shows a failed load inside the dialog, keeps the rest of the shell, and retries it", async () => {
    vi.spyOn(reporter, "capture").mockImplementation(() => {});
    vi.spyOn(console, "error").mockImplementation(() => {});
    const load = vi
      .fn<() => Promise<{ CommandSearch: typeof Search }>>()
      .mockRejectedValueOnce(new TypeError("Failed to fetch dynamically imported module"))
      .mockResolvedValue({ CommandSearch: Search });
    render(
      <>
        <Held />
        <Dialog open>
          <SearchSlot load={load} onDone={() => {}} />
        </Dialog>
      </>,
    );
    fireEvent.change(screen.getByLabelText("held"), { target: { value: "Setoran 10.000" } });

    const retry = await screen.findByRole("button", { name: m.error_retry() });
    expect(screen.getByRole("dialog")).toContainElement(retry);
    expect(screen.getByLabelText("held")).toHaveValue("Setoran 10.000");

    fireEvent.click(retry);
    expect(await screen.findByText("Cari halaman")).toBeInTheDocument();
    expect(load).toHaveBeenCalledTimes(2);
    expect(screen.getByLabelText("held")).toHaveValue("Setoran 10.000");
  });
});
