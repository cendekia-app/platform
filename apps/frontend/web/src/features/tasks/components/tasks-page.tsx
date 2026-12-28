import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@heroicons/react/16/solid";
import { CalendarDaysIcon } from "@heroicons/react/20/solid";
import { type ReactNode, useMemo, useState } from "react";

import { demoTasks, personById, personIdByName } from "../hooks/demo-tasks";
import { inScope, matches } from "../model/board";
import type { TaskScope, TaskStatus, WorkTask } from "../model/task";
import type { TaskRepository } from "../model/task-repository";
import { NewTaskDialog } from "./new-task-dialog";
import { TaskBoard } from "./task-board";
import { TaskSheet } from "./task-sheet";

type TasksPageProps = {
  unitName?: string | null;
  viewerName?: string | null;
  onNavigate?: (route: string) => void;
  /** What waits for this person across the modules: the whole page until people can hand each other work. */
  waiting?: ReactNode;
};

/**
 * Tugas: one board for the whole institution. People hand work to each other here, and tasks a
 * module raises sit beside them, so nobody keeps a second list.
 */
export function TasksPage({ unitName, viewerName, onNavigate, waiting }: TasksPageProps) {
  const [repository] = useState<TaskRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoTasks(unitName) : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_tasks()} />
        <Block>{waiting}</Block>
      </Page>
    );
  }

  return (
    <TasksBoardView
      repository={repository}
      viewerName={viewerName}
      onNavigate={onNavigate ?? (() => {})}
    />
  );
}

export function TasksBoardView({
  repository,
  viewerName,
  onNavigate,
}: {
  repository: TaskRepository;
  viewerName?: string | null;
  onNavigate: (route: string) => void;
}) {
  const [tasks, setTasks] = useState<WorkTask[]>(() => repository.list());
  const viewerId = useMemo(
    () => personIdByName(repository.people, viewerName),
    [repository.people, viewerName],
  );
  const viewer = useMemo(
    () => personById(repository.people, viewerId),
    [repository.people, viewerId],
  );
  const mineCount = tasks.filter(
    (task) => task.assignees.includes(viewerId) && task.status !== "done",
  ).length;
  const [scope, setScope] = useState<TaskScope>(mineCount > 0 ? "mine" : "team");
  const [query, setQuery] = useState("");
  const [openId, setOpenId] = useState<string | null>(null);
  const [adding, setAdding] = useState<TaskStatus | null>(null);

  const count = (targetScope: TaskScope) =>
    inScope(tasks, viewerId, targetScope).filter((task) => task.status !== "done").length;

  const shown = useMemo(
    () => inScope(tasks, viewerId, scope).filter((task) => matches(task, query)),
    [tasks, viewerId, scope, query],
  );

  const openTask = tasks.find((task) => task.id === openId) ?? null;

  return (
    <Page>
      <PageHeader
        title={m.nav_tasks()}
        actions={
          <>
            <Button onClick={() => onNavigate("/calendar")}>
              <CalendarDaysIcon aria-hidden />
              {m.nav_calendar()}
            </Button>
            <Button variant="primary" onClick={() => setAdding("todo")}>
              <PlusIcon aria-hidden />
              {m.tasks_new()}
            </Button>
          </>
        }
      />
      <Block className="@container">
        <Toolbar
          search={query}
          onSearch={setQuery}
          placeholder={m.tasks_search_placeholder()}
          status={{
            value: scope,
            onChange: setScope,
            options: [
              { value: "mine", label: m.tasks_scope_mine(), count: count("mine") },
              { value: "given", label: m.tasks_scope_given(), count: count("given") },
              { value: "team", label: m.tasks_scope_team(), count: count("team") },
            ],
          }}
        />
      </Block>
      <Block fill className="@container">
        <TaskBoard
          tasks={shown}
          people={repository.people}
          todayIso={repository.todayIso}
          onOpen={setOpenId}
          onMove={(id, to, beforeId) => setTasks(repository.move(id, to, beforeId))}
          onAdd={setAdding}
        />
      </Block>
      <TaskSheet
        task={openTask}
        people={repository.people}
        viewer={viewer}
        todayIso={repository.todayIso}
        onOpenChange={(open) => {
          if (!open) setOpenId(null);
        }}
        onUpdate={(id, patch) => setTasks(repository.update(id, patch))}
        onRemove={(id) => setTasks(repository.remove(id))}
        onRestore={(task) => setTasks(repository.restore(task))}
        onOpenSource={(route) => {
          setOpenId(null);
          onNavigate(route);
        }}
      />
      <NewTaskDialog
        key={adding ?? "none"}
        status={adding}
        people={repository.people}
        creatorId={viewerId}
        todayIso={repository.todayIso}
        onClose={() => setAdding(null)}
        onCreate={(input) => {
          repository.add(input);
          setTasks(repository.list());
        }}
      />
    </Page>
  );
}
