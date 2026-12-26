import { createFileRoute } from "@tanstack/react-router";

import { SavingsTasks } from "~/features/custody";
import { useCustodyAccess } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function TasksRoute() {
  const [unit] = useActiveUnit();
  const grants = useCustodyAccess();
  return <SavingsTasks key={unit} unit={unit} allowed={grants.tasks} loading={grants.loading} />;
}
export const Route = createFileRoute("/savings/tasks")({ component: TasksRoute });
