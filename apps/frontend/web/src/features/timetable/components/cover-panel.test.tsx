import { ApiError } from "@cendekia/api-client";
import type { CoverBlock, Timetable } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { timetableApi } from "../hooks/timetable-api";
import { CoverPanel } from "./cover-panel";

const day = "2099-02-12";
const timetable: Timetable = {
  hours: { version: 1, days: [] },
  classes: [],
  teaching: [],
  groups: [],
};
const slot = { teachingId: "t", staffId: "s", firstHour: 1, lastHour: 2, day };

afterEach(() => {
  vi.restoreAllMocks();
});

it.each([true, false])(
  "reopens from the current day after a conflict (undo %s)",
  async (canUndo) => {
    const block: CoverBlock = {
      slot,
      status: "swap",
      version: 2,
      written: false,
      task: "Lama",
      free: [],
      canUndo,
    };
    const current: CoverBlock = {
      ...block,
      status: "vacant",
      canUndo: false,
      version: 4,
      task: "Baru",
    };
    vi.spyOn(timetableApi, "cover")
      .mockResolvedValueOnce({ items: [block] })
      .mockResolvedValue({ items: [current] });
    const save = vi
      .spyOn(timetableApi, "saveCover")
      .mockRejectedValueOnce(new ApiError(412, "Jadwal berubah"))
      .mockResolvedValue({ items: [current] });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <CoverPanel
          unit="unit"
          year="year"
          timetable={timetable}
          day={day}
          onDay={vi.fn<(day: string) => void>()}
        />
      </QueryClientProvider>,
    );
    fireEvent.click(
      await screen.findByRole("button", { name: canUndo ? m.cv_undo() : m.cv_edit() }),
    );
    const dialog = within(await screen.findByRole("dialog"));
    if (!canUndo) fireEvent.change(dialog.getByRole("textbox"), { target: { value: "Draf" } });
    fireEvent.click(dialog.getByRole("button", { name: canUndo ? m.cv_undo() : m.cv_save() }));
    await screen.findByText(m.cv_vacant());
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(save).toHaveBeenCalledTimes(1);
    fireEvent.click(screen.getByRole("button", { name: m.cv_edit() }));
    const reopened = within(await screen.findByRole("dialog"));
    expect(reopened.getByRole("textbox")).toHaveValue("Baru");
    fireEvent.click(reopened.getByRole("button", { name: m.cv_save() }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    expect(save.mock.calls.map((call) => call[2])).toEqual([2, 4]);
  },
);
