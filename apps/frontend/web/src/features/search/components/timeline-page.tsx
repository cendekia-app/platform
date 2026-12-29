import { ApiError } from "@cendekia/api-client";
import type { TimelineChoice, TimelineEntry } from "@cendekia/api-client/search";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { CalendarDotsIcon, LockIcon, StudentIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { useRepositories } from "~/providers/repositories";

import { conversation } from "../model/records";
import { LoadingRecords, ReadError } from "./read-state";

const labels = {
  hadir: m.search_present,
  sakit: m.search_ill,
  izin: m.search_permitted,
  alpa: m.search_absence,
  late: m.search_late,
  score: m.search_marks,
  due: m.search_due,
  award: m.search_award,
  incident: m.search_incident,
  visit: m.search_visit,
  letter: m.search_letter,
};
const pupilIcon = <StudentIcon />;
const datesIcon = <CalendarDotsIcon />;
const option = ({ id, name }: TimelineChoice) => ({ value: id, label: name });

/** Often a teacher without a class of their own (spec 0074 FR-001), but a read-only membership is refused alike. */
const isClosed = (error: unknown) =>
  error instanceof ApiError && error.type?.endsWith("/problems/history-denied");

export function TimelinePage({ unit }: { unit: string }) {
  const { search } = useRepositories();
  const classes = useQuery({
    queryKey: ["search", unit, "classes"],
    queryFn: () => search.classes(unit),
    gcTime: 0,
    retry: false,
  });
  if (isClosed(classes.error))
    return (
      <Page>
        <PageHeader title={m.search_timeline()} />
        <Block>
          <Card>
            <EmptyState
              icon={<LockIcon />}
              title={m.search_timeline_closed()}
              description={m.search_timeline_closed_hint()}
            />
          </Card>
        </Block>
      </Page>
    );
  if (classes.isError) return <ReadError error={classes.error} refetch={classes.refetch} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.search_timeline()} />
      <Block>
        {classes.isPending ? (
          <LoadingRecords />
        ) : classes.data.items.length === 0 ? (
          <EmptyState title={m.search_classes_empty()} />
        ) : (
          <ChooseStudent unit={unit} classes={classes.data.items} />
        )}
      </Block>
    </Page>
  );
}

function ChooseStudent({ unit, classes }: { unit: string; classes: TimelineChoice[] }) {
  const { search } = useRepositories();
  const [selected, select] = useState("");
  const [picked, pick] = useState("");
  const classId =
    classes.find((c) => c.id === selected)?.id ?? (classes.length === 1 ? classes[0]!.id : "");
  const pupils = useQuery({
    queryKey: ["search", unit, "pupils", classId],
    queryFn: () => search.pupils(unit, classId),
    enabled: !!classId,
    gcTime: 0,
    retry: false,
  });
  const student = pupils.isSuccess ? pupils.data.items.find((p) => p.id === picked) : undefined;
  return (
    <div className="grid items-start gap-3 sm:grid-cols-12">
      <Card className="sm:col-span-5 lg:col-span-4">
        <CardBody className="grid gap-4">
          <Field label={m.search_class()}>
            <Select
              value={classId}
              onValueChange={(id) => {
                select(id);
                pick("");
              }}
              placeholder={m.search_pick_class()}
              options={classes.map(option)}
            />
          </Field>
          <Field label={m.search_pupil()}>
            {classId && pupils.isPending ? (
              <Skeleton className="h-10" />
            ) : (
              <SearchSelect
                name="studentId"
                value={student?.id ?? ""}
                disabled={!pupils.isSuccess || !pupils.data.items.length}
                placeholder={m.search_pick_student()}
                onValueChange={pick}
                options={pupils.isSuccess ? pupils.data.items.map(option) : []}
              />
            )}
          </Field>
        </CardBody>
      </Card>
      <div className="min-w-0 sm:col-span-7 lg:col-span-8">
        {pupils.isError ? (
          <ReadError error={pupils.error} refetch={pupils.refetch} />
        ) : student ? (
          <Card>
            <CardBody>
              <h2 className="mb-1 text-lg font-semibold">{student.name}</h2>
              <PupilHistory key={student.id} unit={unit} studentId={student.id} />
            </CardBody>
          </Card>
        ) : (
          <Card>
            <EmptyState
              icon={pupilIcon}
              title={
                pupils.data?.items.length === 0 ? m.search_class_empty() : m.search_pick_first()
              }
            />
          </Card>
        )}
      </div>
    </div>
  );
}

export function PupilHistory({ unit, studentId }: { unit: string; studentId: string }) {
  const { search } = useRepositories();
  const query = useQuery({
    queryKey: ["search", unit, "pupil", studentId],
    queryFn: () => search.records(unit, studentId),
    gcTime: 0,
    retry: false,
  });
  if (query.isPending) return <LoadingRecords />;
  if (query.isError) return <ReadError error={query.error} refetch={query.refetch} />;
  return query.data.items.length ? (
    <DatedFacts items={query.data.items} />
  ) : (
    <EmptyState icon={datesIcon} title={m.search_no_entries()} />
  );
}

function DatedFacts({ items }: { items: TimelineEntry[] }) {
  const [limit, show] = useState(12);
  const [showPresent, toggle] = useState(false);
  const { dates, present, hasBills } = conversation(items, showPresent);
  return (
    <>
      <p className="mb-3 text-sm text-muted-foreground">
        {hasBills ? m.search_lookback_bills() : m.search_lookback()}
      </p>
      {present > 0 && (
        <div className="mb-3 flex flex-wrap items-center justify-between gap-1 rounded-md bg-subtle px-3 py-2 text-sm">
          <span className="font-medium tabular-nums">
            {m.search_attended({ count: formatNumber(present) })}
          </span>
          <Button
            variant="ghost"
            aria-expanded={showPresent}
            onClick={() => {
              toggle(!showPresent);
              show(12);
            }}
          >
            {showPresent ? m.search_hide_present() : m.search_show_present()}
          </Button>
        </div>
      )}
      <ol className="@container divide-y">
        {dates.slice(0, limit).map(({ day, entries }) => (
          <li key={day} className="grid gap-1.5 py-3 text-sm first:pt-0 @md:grid-cols-[8rem_1fr]">
            <time dateTime={day} className="text-muted-foreground tabular-nums">
              {formatDate(new Date(day), { month: "short" })}
            </time>
            <ul className="grid min-w-0 gap-2">
              {entries.map((entry, index) => (
                <li
                  key={entry.kind + String(index)}
                  className="flex flex-wrap justify-between gap-x-3 gap-y-1"
                >
                  <span className="font-medium">{labels[entry.kind]()}</span>
                  {entry.detail && <span>{entry.detail}</span>}
                  {entry.balance !== undefined && (
                    <strong className="font-semibold tabular-nums">
                      {formatRupiah(entry.balance)}
                    </strong>
                  )}
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ol>
      {dates.length > limit && <Button onClick={() => show(limit + 12)}>{m.search_more()}</Button>}
    </>
  );
}
