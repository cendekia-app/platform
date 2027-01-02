import type { PupilTahfizh, TahfizhProgress } from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { BookOpenTextIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { SyahadahButton } from "~/components/documents/syahadah";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";
import { goalFacts, readOnText } from "~/lib/memorisation";
import { useRepositories } from "~/providers/repositories";

import { keys, tahfizhApi } from "../hooks/tahfizh-api";
import { type Group, groupsOf } from "../model/groups";
import { agoText, sumText, waitedLongest } from "../model/standing";
import { DepositSheet, type Kind } from "./deposit-sheet";
import { ExamSheet } from "./exam-sheet";
import { GoalSheet } from "./goal-sheet";
import { PupilSheet } from "./pupil-sheet";
import { PrincipalUnit } from "./record-lists";

/** How far the pupils of a circle or class are, and where a teacher records what they recite (0061 FR-004). */
export function MemorisationPage({
  unit,
  principal,
}: {
  unit: string | null;
  principal: string | null;
}) {
  return unit ? (
    <PrincipalUnit value={principal}>
      <Groups key={unit} unit={unit} principal={principal} />
    </PrincipalUnit>
  ) : (
    <PickUnit title={m.nav_memorisation()} />
  );
}

function Groups({ unit, principal }: { unit: string; principal: string | null }) {
  const { syahadah } = useRepositories();
  const [asked, ask] = useQueryState("kelompok", parseAsString.withOptions({ history: "push" }));
  const query = useQuery({
    queryKey: keys.halaqahs(unit),
    queryFn: () => tahfizhApi.halaqahs(unit),
  });
  const groups = query.data ? groupsOf(query.data) : [];
  const group = groups.find(({ id }) => id === asked) ?? groups[0];
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_memorisation()}
        actions={
          group &&
          groups.length > 1 && (
            <Select
              aria-label={m.thf_group()}
              className="w-48"
              value={group.id}
              onValueChange={(id) => void ask(id)}
              options={groups.map(({ id, name }) => ({ value: id, label: name }))}
            />
          )
        }
      />
      <Block>
        {principal === unit && (
          <SyahadahButton
            search
            read={(number) => syahadah.find(unit, number)}
            cancel={(id, reason, key) => syahadah.cancel(unit, id, reason, key)}
          />
        )}
        {group ? (
          <Standings key={group.id} unit={unit} group={group} />
        ) : (
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => <EmptyState title={m.thf_no_group()} description={m.thf_no_group_hint()} />}
            </ListState>
          </Card>
        )}
      </Block>
    </Page>
  );
}

const columnsOf = (reads: boolean): DataColumn[] => [
  { label: m.thf_pupil(), main: true },
  ...(reads
    ? [{ label: m.hafalan_read_on(), width: "w-40", hide: "@2xl" } satisfies DataColumn]
    : []),
  { label: m.thf_goal(), width: "w-40", hide: "@2xl" },
  { label: m.thf_last(), width: "w-32", align: "right", strong: true, hide: "@md" },
];

type Opened = { pupil: string; view: "record" | "detail" } | { pupil: string; book: string };

function Standings({ unit, group }: { unit: string; group: Group }) {
  const client = useQueryClient();
  const [opened, open] = useState<Opened>();
  const [kind, setKind] = useState<Kind>("new");
  const [picked, pick] = useState<Set<string>>(() => new Set());
  const [aiming, aim] = useState(false);
  const query = useQuery({
    queryKey: keys.group(unit, group.id),
    queryFn: () => tahfizhApi.group(unit, group),
    gcTime: 0,
  });
  const pupil = query.data?.pupils.find(({ studentId }) => studentId === opened?.pupil);
  const close = () => {
    open(undefined);
    // What a pupil knew before is a rare, single record: kept, it would hide today's deposits.
    if (kind === "earlier") setKind("new");
  };
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.progress(unit) });
    toast.success(text);
    close();
    aim(false);
    pick(new Set());
  };
  return (
    <>
      <Card>
        <CardHeader icon={<BookOpenTextIcon />} title={group.name} />
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data?.pupils.length === 0 ? <EmptyState title={m.thf_nobody()} /> : undefined
          }
        >
          {(data) => (
            <DataList
              columns={columnsOf(readsAnywhere(data))}
              {...(data.canWrite && { selected: picked, onSelect: pick })}
              rows={waitedLongest(data.pupils).map((row) => ({
                key: row.studentId,
                onClick: () =>
                  open({ pupil: row.studentId, view: data.canWrite ? "record" : "detail" }),
                cells: cellsOf(row, data),
              }))}
            />
          )}
        </ListState>
      </Card>
      <BulkBar
        count={picked.size}
        onClear={() => pick(new Set())}
        actions={
          <Button variant="primary" onClick={() => aim(true)}>
            {m.thf_goal_set()}
          </Button>
        }
      />
      {query.data && aiming && (
        <GoalSheet
          unit={unit}
          pupils={query.data.pupils
            .filter(({ studentId }) => picked.has(studentId))
            .map(({ studentId, studentName }) => ({ id: studentId, name: studentName }))}
          books={query.data.books}
          today={query.data.today}
          onSaved={settle}
          onClose={() => aim(false)}
        />
      )}
      {query.data && pupil && opened && (
        <Opening
          {...{ unit, pupil, opened, open, close, settle, kind }}
          data={query.data}
          onKind={setKind}
        />
      )}
    </>
  );
}

/** The window over the list: a deposit, the test of a book, or everything about the pupil. */
function Opening({
  unit,
  data,
  pupil,
  opened,
  open,
  close,
  settle,
  kind,
  onKind,
}: {
  unit: string;
  data: TahfizhProgress;
  pupil: PupilTahfizh;
  opened: Opened;
  open: (next: Opened) => void;
  close: () => void;
  settle: (text: string) => void;
  kind: Kind;
  onKind: (kind: Kind) => void;
}) {
  const { studentId, studentName } = pupil;
  const { juz, books, today } = data;
  if ("book" in opened)
    return (
      <ExamSheet
        {...{ unit, pupil, books, today }}
        book={opened.book}
        onSaved={() => settle(m.thf_exam_saved())}
        onClose={close}
      />
    );
  if (opened.view === "detail")
    return (
      <PupilSheet unit={unit} student={{ id: studentId, name: studentName }} onClose={close} />
    );
  return (
    <DepositSheet
      {...{ unit, pupil, juz, books, today, kind, onKind }}
      onSaved={() => settle(m.thf_saved({ name: studentName }))}
      onOpenPupil={() => open({ pupil: studentId, view: "detail" })}
      onTest={(book) => open({ pupil: studentId, book })}
      onClose={close}
    />
  );
}

/** A school that only hears memorisation sees nothing about reading. */
const readsAnywhere = ({ books, pupils }: TahfizhProgress) =>
  books.some(({ archived }) => !archived) || pupils.some(({ lastRead }) => lastRead !== undefined);

function cellsOf(pupil: PupilTahfizh, data: TahfizhProgress) {
  const { books, today } = data;
  const reads = readsAnywhere(data);
  const reading = readOnText(pupil.readOn, books);
  const last = agoText(pupil.heardOn, today);
  const { goal } = pupil;
  return [
    <span key="pupil" className="flex min-w-0 flex-col gap-0.5">
      <span>{pupil.studentName}</span>
      <span className="tabular @md:hidden">
        {m.thf_last()}: {last}
      </span>
      <span className="text-sm font-normal text-muted-foreground tabular">{sumText(pupil)}</span>
      {reads && (
        <span className="text-sm font-normal text-muted-foreground tabular @2xl:hidden">
          {reading}
        </span>
      )}
    </span>,
    ...(reads ? [reading] : []),
    goal ? (
      <span key="goal" className="flex min-w-0 flex-col gap-0.5">
        {goalFacts(goal, books).map(({ label, value }) => (
          <span key={label}>{value}</span>
        ))}
        <span>{m.thf_goal_until({ date: shortPlainDay(goal.by) })}</span>
      </span>
    ) : (
      "–"
    ),
    last,
  ];
}
