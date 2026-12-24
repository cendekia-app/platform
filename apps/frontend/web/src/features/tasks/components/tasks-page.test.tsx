import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoTasks } from "../hooks/demo-tasks";
import { checklistDone, columns, dueInfo, inScope, matches, moveTask } from "../model/board";
import { TasksBoardView, TasksPage } from "./tasks-page";

afterEach(() => vi.unstubAllEnvs());

describe("tasks board domain rules", () => {
  it("filters by scope and query, and sorts columns by order", () => {
    const repo = demoTasks("SD Bina Bangsa");
    const all = repo.list();

    expect(inScope(all, "sri", "mine").every((t) => t.assignees.includes("sri"))).toBe(true);
    expect(
      inScope(all, "maryam", "given").every(
        (t) => t.creator === "maryam" && !t.assignees.includes("maryam"),
      ),
    ).toBe(true);
    expect(inScope(all, "admin", "team")).toHaveLength(all.length);

    const matched = all.filter((t) => matches(t, "proyektor"));
    expect(matched).toHaveLength(1);
    expect(matched[0]?.id).toBe("w7");

    const grouped = columns(all);
    expect(grouped.todo.length).toBeGreaterThan(0);
    expect(grouped.doing.length).toBeGreaterThan(0);
    expect(grouped.review.length).toBeGreaterThan(0);
    expect(grouped.done.length).toBeGreaterThan(0);
  });

  it("moves normal tasks across columns but refuses moving module tasks to done", () => {
    const repo = demoTasks("SD Bina Bangsa");
    const all = repo.list();

    const movedNormal = moveTask(all, "w2", "done");
    expect(movedNormal.find((t) => t.id === "w2")?.status).toBe("done");

    const refusedModule = moveTask(all, "w1", "done");
    expect(refusedModule.find((t) => t.id === "w1")?.status).toBe("todo");

    const movedModule = moveTask(all, "w1", "doing");
    expect(movedModule.find((t) => t.id === "w1")?.status).toBe("doing");
  });

  it("computes due status and checklist completion counts", () => {
    const repo = demoTasks("SD Bina Bangsa");
    const all = repo.list();
    const w1 = all.find((t) => t.id === "w1")!;
    const w2 = all.find((t) => t.id === "w2")!;
    const w12 = all.find((t) => t.id === "w12")!;

    expect(dueInfo(w1, repo.todayIso)).toEqual({
      kind: "today",
      time: "15.00",
      late: false,
      soon: true,
    });
    expect(dueInfo(w12, repo.todayIso)).toEqual({
      kind: "late",
      days: 3,
      late: true,
      soon: false,
    });
    expect(checklistDone(w2)).toBe(1);
  });
});

describe("TasksPage", () => {
  it("shows what waits, and no demo board, on the real API", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(
      <TasksPage
        waiting={<p>yang menunggu</p>}
        unitName="SD Bina Bangsa"
        viewerName="Hana Prameswari"
      />,
    );
    expect(screen.getByText("yang menunggu")).toBeVisible();
    expect(screen.queryByPlaceholderText(m.tasks_search_placeholder())).toBeNull();
  });

  it("renders all four columns, filters by search, and navigates to calendar", () => {
    const onNavigate = vi.fn<(route: string) => void>();
    render(
      <TasksBoardView
        repository={demoTasks("SD Bina Bangsa")}
        viewerName="Hana Prameswari"
        onNavigate={onNavigate}
      />,
    );

    expect(screen.getByRole("region", { name: m.tasks_status_todo() })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: m.tasks_status_doing() })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: m.tasks_status_review() })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: m.tasks_status_done() })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: m.nav_calendar() }));
    expect(onNavigate).toHaveBeenCalledWith("/calendar");

    fireEvent.change(screen.getByPlaceholderText(m.tasks_search_placeholder()), {
      target: { value: "proyektor" },
    });
    expect(screen.getByText("Perbaiki proyektor ruang 4B")).toBeVisible();
    expect(screen.queryByText("Hitung amplop Kelas 4B dan 3D")).toBeNull();
  });

  it("opens task detail sheet, adds checklist items, and navigates to module source", () => {
    const onNavigate = vi.fn<(route: string) => void>();
    render(
      <TasksBoardView
        repository={demoTasks("SD Bina Bangsa")}
        viewerName="Hana Prameswari"
        onNavigate={onNavigate}
      />,
    );

    // Normal task: can add checklist item and delete
    fireEvent.click(screen.getByRole("button", { name: "Susun jadwal remedial STS kelas 5" }));
    const sheet = screen.getByRole("dialog");
    expect(within(sheet).getByText("1/3")).toBeVisible();

    fireEvent.change(within(sheet).getByLabelText(m.tasks_checklist_label()), {
      target: { value: "Siapkan soal remedial" },
    });
    fireEvent.click(within(sheet).getByRole("button", { name: m.tasks_checklist_add() }));
    expect(within(sheet).getByText("1/4")).toBeVisible();
    expect(within(sheet).getByRole("button", { name: m.tasks_delete() })).toBeVisible();

    fireEvent.click(within(sheet).getByRole("button", { name: m.tasks_delete() }));
    expect(screen.queryByText("Susun jadwal remedial STS kelas 5")).toBeNull();

    // Module-sourced task: shows "Buka Serah terima" instead of Delete
    fireEvent.click(screen.getByRole("button", { name: "Hitung amplop Kelas 4B dan 3D" }));
    const sourceSheet = screen.getByRole("dialog");
    expect(within(sourceSheet).queryByRole("button", { name: m.tasks_delete() })).toBeNull();
    fireEvent.click(
      within(sourceSheet).getByRole("button", {
        name: m.tasks_open_source({ source: "Serah terima" }),
      }),
    );
    expect(onNavigate).toHaveBeenCalledWith("/savings/handovers");
  });

  it("validates required title and creates a new task from the dialog", () => {
    render(
      <TasksBoardView
        repository={demoTasks("SD Bina Bangsa")}
        viewerName="Hana Prameswari"
        onNavigate={vi.fn<(route: string) => void>()}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: m.tasks_new() }));
    const dialog = screen.getByRole("dialog");

    fireEvent.click(within(dialog).getByRole("button", { name: m.tasks_create() }));
    expect(within(dialog).getByText(m.tasks_field_title_error())).toBeVisible();

    fireEvent.change(within(dialog).getByLabelText(m.tasks_field_title()), {
      target: { value: "Siapkan absensi upacara Senin" },
    });
    fireEvent.click(within(dialog).getByRole("button", { name: m.tasks_create() }));

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByText("Siapkan absensi upacara Senin")).toBeVisible();
  });
});
