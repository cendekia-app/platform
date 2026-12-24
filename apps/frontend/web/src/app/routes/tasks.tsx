import { m } from "@cendekia/i18n/messages";
import { CheckCircleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { PageMessage } from "~/components/states/page-message";
import { shellQueryKey, useScopeUnit } from "~/features/shell";
import { TasksPage } from "~/features/tasks";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { Waiting } from "./-waiting";
import { useApprovalTopics } from "./-waiting-topics";

const nothing = (
  <PageMessage icon={<CheckCircleIcon aria-hidden />} description={m.waiting_none_next()}>
    {m.waiting_none()}
  </PageMessage>
);

function WaitingForMe() {
  const unit = useScopeUnit();
  const approvals = useApprovalTopics();
  if (!unit) return <PageMessage>{m.waiting_pick_unit()}</PageMessage>;
  return <Waiting unit={unit} more={approvals} empty={nothing} />;
}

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
      waiting={<WaitingForMe />}
      onNavigate={(route) => {
        void navigate({ to: route as never });
      }}
    />
  );
}

export const Route = createFileRoute("/tasks")({ component: TasksRoute });
