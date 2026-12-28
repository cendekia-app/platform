import type { RepairJob, RepairRegister } from "@cendekia/api-client/procurement";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useMemo, useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Pager } from "~/components/directory/directory-card";

import { jobList, jobStatus, months } from "../model/jobs";
import { day } from "../model/register";

const monthLabel = new Intl.DateTimeFormat("id-ID", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

function statusText(job: RepairJob, today: string) {
  return {
    completed: m.fac_completed(),
    danger: m.fac_priority(),
    new: m.fac_new(),
    overdue: m.prc_overdue(),
    urgent: m.fac_urgent(),
    planned: m.fac_planned(),
    assigned: m.fac_assigned(),
  }[jobStatus(job, today)];
}

export function JobBadge({ job, today }: { job: RepairJob; today: string }) {
  const key = jobStatus(job, today);
  return (
    <Badge
      tone={
        key === "danger" ? "danger" : key === "urgent" || key === "overdue" ? "warning" : "neutral"
      }
    >
      {statusText(job, today)}
    </Badge>
  );
}

function download(data: RepairRegister, shown: RepairJob[]) {
  return (
    <ExportMenu
      subject={m.fac_title()}
      filtered={shown.length !== data.items.length}
      table={(filtered) => ({
        header: [
          m.fac_raised(),
          m.fac_kind(),
          m.fac_place(),
          m.fac_job(),
          m.fac_reporter(),
          m.fac_worker(),
          m.fac_schedule(),
          m.prc_state(),
          m.fac_result(),
          m.fac_closed(),
        ],
        rows: (filtered ? shown : data.items).map((j) => [
          day(j.reported),
          j.planned ? m.fac_maintenance() : m.fac_repair(),
          j.place,
          j.issue,
          j.reporter.name,
          j.worker ?? "",
          j.assignment ? day(j.assignment.due) : "",
          statusText(j, data.today),
          j.result ?? "",
          j.closed ? day(j.closed) : "",
        ]),
      })}
    />
  );
}

function row(job: RepairJob, today: string, show: (job: RepairJob) => void) {
  const date = job.assignment ? day(job.assignment.due) : m.fac_unscheduled();
  return {
    key: job.id,
    onClick: () => show(job),
    cells: [
      <div className="grid min-w-0 gap-1 wrap-anywhere" key="job">
        <span className="font-medium">{job.issue}</span>
        <span className="text-sm text-muted-foreground">{job.place}</span>
        <span className="flex flex-wrap items-center gap-2 text-sm @xl:hidden">
          <JobBadge job={job} today={today} />
          {job.assignment && date}
        </span>
      </div>,
      job.worker ?? (job.assignment ? m.prc_no_staff() : ""),
      date,
      <JobBadge key="badge" job={job} today={today} />,
    ],
  };
}

type Props = { data: RepairRegister; show: (job: RepairJob) => void };
export function Jobs({ data, show }: Props) {
  const [search, find] = useState("");
  const [filter, choose] = useState("all");
  const [month, select] = useState("*");
  const [start, page] = useState(0);
  const shown = jobList(data.items, search, filter, month === "*" ? "" : month);
  const filters = {
    all: m.prc_all(),
    open: m.fac_open(),
    danger: m.fac_priority(),
    calendar: m.fac_agenda(),
    done: m.fac_completed(),
  };
  const choices = (
    <>
      <Select
        aria-label={m.fac_queue()}
        value={filter}
        onValueChange={(v) => {
          choose(v);
          page(0);
        }}
        options={Object.entries(filters).map(([value, label]) => ({ label, value }))}
      />
      {filter === "calendar" && (
        <Select
          aria-label={m.fac_month()}
          value={month}
          onValueChange={(v) => {
            select(v);
            page(0);
          }}
          options={[
            { value: "*", label: m.fac_all_months() },
            ...months(data.items).map((value) => ({
              value,
              label: monthLabel.format(new Date(value + "-01")),
            })),
          ]}
        />
      )}
    </>
  );
  const clear = useMemo(
    () => (
      <Button
        onClick={() => {
          find("");
          choose("all");
          select("*");
          page(0);
        }}
      >
        {m.prc_clear()}
      </Button>
    ),
    [],
  );
  const empty = useMemo(() => <EmptyState title={m.prc_no_results()} action={clear} />, [clear]);
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={(v) => {
          find(v);
          page(0);
        }}
        placeholder={m.fac_search()}
        filters={choices}
        actions={download(data, shown)}
      />
      <DataList
        columns={[
          { label: m.fac_job(), main: true },
          { label: m.fac_worker(), hide: "@2xl" },
          { label: m.fac_schedule(), hide: "@xl" },
          { label: m.prc_state(), hide: "@xl", align: "right", width: "w-44" },
        ]}
        rows={shown.slice(start, start + 20).map((j) => row(j, data.today, show))}
        empty={empty}
      />
      <Pager
        previous={start ? () => page(start - 20) : undefined}
        next={shown.length > start + 20 ? () => page(start + 20) : undefined}
      />
    </>
  );
}
