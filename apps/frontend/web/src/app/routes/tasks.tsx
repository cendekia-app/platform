import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { shellQueryKey } from "~/features/shell";
import { TasksPage } from "~/features/tasks";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function TasksRoute() {
  const [unit] = useActiveUnit();
  const navigate = useNavigate();
  const { shell } = useRepositories();
  const isDemo = import.meta.env.VITE_API_MOCK === "true";
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: isDemo,
  });
  const activeUnitName = data?.units.find((item) => item.id === unit)?.name ?? null;

  return (
    <TasksPage
      key={`${unit ?? "none"}:${activeUnitName ?? ""}`}
      unitName={activeUnitName}
      viewerName={data?.person ?? null}
      onNavigate={(route) => {
        void navigate({ to: route as never });
      }}
    />
  );
}

export const Route = createFileRoute("/tasks")({ component: TasksRoute });
