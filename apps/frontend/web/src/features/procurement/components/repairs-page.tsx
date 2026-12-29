import type { RepairJob, RepairRegister } from "@cendekia/api-client/procurement";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  CalendarPlusIcon,
  CheckIcon,
  PlusIcon,
  UserPlusIcon,
  WrenchIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { schoolRegister } from "../api/register";
import { day } from "../model/register";
import { Details, Fact } from "./controls";
import { AssignmentForm, CompletionForm, ReportForm } from "./repair-forms";
import { Jobs, JobBadge } from "./repair-list";
import { RequestEntry } from "./request-entry";

type Action = "report" | "plan" | "assign" | "close" | "parts";
type Grants = Record<Action, boolean>;
type Props = { unit: string; can: Grants };

function Evidence({ photo, label }: { photo: string; label: string }) {
  return (
    <figure className="grid gap-2">
      <figcaption className="text-muted-foreground">{label}</figcaption>
      <img
        src={"data:image/jpeg;base64," + photo}
        alt={label}
        className="max-h-72 w-full rounded-lg object-contain"
      />
    </figure>
  );
}
function Photos({ unit, job }: { unit: string; job: RepairJob }) {
  const query = useQuery({
    queryKey: ["procurement", unit, "photos", job.id, job.version],
    queryFn: () => schoolRegister(unit).photos(job.id),
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => (
        <>
          {data.after && <Evidence photo={data.after} label={m.fac_after()} />}
          {data.before && <Evidence photo={data.before} label={m.fac_before()} />}
        </>
      )}
    </ListState>
  );
}

function jobActions(job: RepairJob, can: Grants, open: (which: Action) => void) {
  return (
    !job.closed &&
    can.assign && (
      <>
        {job.assignment && can.close && (
          <Button variant="primary" onClick={() => open("close")}>
            <CheckIcon />
            {m.fac_close()}
          </Button>
        )}
        <Button variant={job.assignment ? undefined : "primary"} onClick={() => open("assign")}>
          <UserPlusIcon />
          {job.assignment ? m.fac_reassign() : m.fac_assign()}
        </Button>
        {!job.purchaseId && can.parts && (
          <Button onClick={() => open("parts")}>
            <PlusIcon />
            {m.fac_parts()}
          </Button>
        )}
      </>
    )
  );
}
function Job({
  job,
  unit,
  can,
  today,
  open,
  close,
}: Props & { job: RepairJob; today: string; open: (which: Action) => void; close: () => void }) {
  const actions = jobActions(job, can, open);
  return (
    <Details title={job.issue} close={close} actions={actions}>
      <div className="flex flex-wrap items-center gap-2">
        <JobBadge job={job} today={today} />
        {job.place}
      </div>
      {job.danger && !job.closed && (
        <p className="font-medium text-destructive-ink">{m.fac_warning()}</p>
      )}
      <dl className="grid gap-4 sm:grid-cols-2">
        <Fact label={m.fac_reporter()}>{job.reporter.name || m.prc_no_staff()}</Fact>
        <Fact label={m.fac_raised()}>{day(job.reported)}</Fact>
        <Fact label={m.fac_worker()}>{job.assignment && (job.worker || m.prc_no_staff())}</Fact>
        <Fact label={m.fac_schedule()}>{job.assignment && day(job.assignment.due)}</Fact>
        <Fact label={m.fac_result()}>{job.result}</Fact>
        <Fact label={m.fac_closed()}>{job.closed && day(job.closed)}</Fact>
      </dl>
      {job.purchaseId && can.parts && <p>{m.fac_requested()}</p>}
      {(job.hasPhoto || job.closed) && <Photos unit={unit} job={job} />}
    </Details>
  );
}

const icon = <WrenchIcon />;
function toolsFor(can: Grants, has: boolean, add: React.ReactNode, open: (which: Action) => void) {
  return (
    <>
      {can.plan && (
        <Button onClick={() => open("plan")}>
          <CalendarPlusIcon />
          {m.fac_plan()}
        </Button>
      )}
      {has && add && <div className="hidden sm:contents">{add}</div>}
    </>
  );
}
const latest = (jobs: RepairJob[], shown?: RepairJob) =>
  jobs.find(({ id }) => id === shown?.id) ?? shown;
function Queue({ data, can, unit }: Props & { data: RepairRegister }) {
  const client = useQueryClient();
  const [shown, show] = useState<RepairJob>();
  const [action, open] = useState<Action>();
  // An open job follows the register; a form keeps the version its person read.
  const job = action ? shown : latest(data.items, shown);
  const props = {
    today: data.today,
    api: schoolRegister(unit),
    close: () => open(undefined),
    done: (text: string) => {
      open(undefined);
      show(undefined);
      toast.success(text);
      void client.invalidateQueries({ queryKey: ["procurement", unit] });
    },
  };
  const add = useMemo(
    () =>
      can.report && (
        <Button variant="primary" onClick={() => open("report")}>
          <PlusIcon />
          {m.fac_report()}
        </Button>
      ),
    [can.report],
  );
  const has = data.items.length > 0;
  const tools = toolsFor(can, has, add, open);
  if (action === "parts" && job) return <RequestEntry {...props} job={job} />;
  return (
    <Page>
      <PageHeader title={m.fac_repair()} actions={tools} />
      <Block>
        <Card>
          {has ? (
            <Jobs data={data} show={show} />
          ) : (
            <EmptyState icon={icon} title={m.fac_empty()} action={add} />
          )}
        </Card>
      </Block>
      {has && add && <ActionDock>{add}</ActionDock>}
      {job && !action && (
        <Job
          job={job}
          can={can}
          unit={unit}
          today={data.today}
          open={(which) => {
            show(job);
            open(which);
          }}
          close={() => show(undefined)}
        />
      )}
      {action === "report" && <ReportForm {...props} />}
      {action === "close" && job && <CompletionForm {...props} job={job} />}
      {(action === "assign" || action === "plan") && (
        <AssignmentForm {...props} staff={data.staff} job={action === "plan" ? undefined : job} />
      )}
    </Page>
  );
}

function Repairs({ unit, can }: Props) {
  const query = useQuery({
    queryKey: ["procurement", unit, "jobs"],
    queryFn: schoolRegister(unit).repairs,
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => <Queue data={data} unit={unit} can={can} />}
    </ListState>
  );
}
export function RepairsPage({ unit, can }: { unit: string | null; can: Grants }) {
  return unit ? <Repairs key={unit} unit={unit} can={can} /> : <PickUnit title={m.fac_repair()} />;
}
