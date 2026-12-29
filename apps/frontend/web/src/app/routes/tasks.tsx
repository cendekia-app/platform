import { m } from "@cendekia/i18n/messages";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CheckCircleIcon } from "@phosphor-icons/react";
import { createFileRoute } from "@tanstack/react-router";

import { PageMessage } from "~/components/states/page-message";
import { useScopeUnit } from "~/features/shell";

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
  return (
    <Page>
      <PageHeader title={m.nav_tasks()} />
      <Block>
        <WaitingForMe />
      </Block>
    </Page>
  );
}
export const Route = createFileRoute("/tasks")({ component: TasksRoute });
