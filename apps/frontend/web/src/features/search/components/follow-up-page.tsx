import type { FollowUpTask } from "@cendekia/api-client/search";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
  SheetFooter,
} from "@cendekia/ui/components/sheet";
import { CheckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { useRepositories } from "~/providers/repositories";

import { LoadingRecords, ReadError } from "./read-state";
import { TaskList, reason, since } from "./task-list";
import { PupilHistory } from "./timeline-page";

type Access = { unit: string; manage: boolean; timeline: boolean };
export function FollowUpPage(props: Access) {
  const { unit } = props;
  const { search } = useRepositories();
  const [selected, select] = useState("");
  const query = useQuery({
    queryKey: ["search", unit, "tasks"],
    queryFn: () => search.tasks(unit),
    gcTime: 0,
    retry: false,
  });
  if (query.isError) return <ReadError error={query.error} refetch={query.refetch} />;
  const task = query.data?.items.find((row) => row.id === selected);
  const refresh = () => void query.refetch();
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.search_tasks()} />
      <Block>
        {query.isPending ? (
          <LoadingRecords />
        ) : (
          <TaskList rows={query.data.items} open={(row) => select(row.id)} refresh={refresh} />
        )}
      </Block>
      {task && (
        <FollowUp key={task.id} {...props} task={task} close={() => select("")} refresh={refresh} />
      )}
    </Page>
  );
}

function FollowUp({
  unit,
  manage,
  timeline,
  task,
  close,
  refresh,
}: Access & { task: FollowUpTask; close: () => void; refresh: () => void }) {
  const { search } = useRepositories();
  const command = useCommand({
    send: () => search.finish(unit, task.id),
    done: () => {
      close();
      refresh();
      toast.success(m.search_finished());
    },
  });
  return (
    <Sheet open onOpenChange={close}>
      <SheetContent width="lg" className="wrap-anywhere">
        <SheetHeader>
          <SheetTitle>
            {task.name} {task.className}
          </SheetTitle>
          <SheetDescription>{since(task)}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="rounded-md bg-subtle p-3 text-sm tabular-nums">
            <p className="text-muted-foreground">{m.search_at_assignment()}</p>
            <p className="font-medium">{reason(task)}</p>
          </div>
          {timeline && (
            <div className="mt-5">
              <h3 className="mb-3 text-sm font-semibold">{m.search_timeline()}</h3>
              <PupilHistory unit={unit} studentId={task.studentId} />
            </div>
          )}
          {manage && <p className="mt-4 text-sm text-muted-foreground">{m.search_after()}</p>}
          <Failure text={command.failure} />
        </SheetBody>
        {manage && (
          <SheetFooter>
            <Button variant="primary" loading={command.busy} onClick={() => command.run(undefined)}>
              <CheckIcon aria-hidden />
              {m.search_finish()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
