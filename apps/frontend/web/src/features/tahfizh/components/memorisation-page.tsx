import type { PupilTahfizh, TahfizhProgress } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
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
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { keys, tahfizhApi } from "../hooks/tahfizh-api";
import { type Group, groupsOf } from "../model/groups";
import { agoText, sumText, waitedLongest } from "../model/standing";
import { DepositSheet } from "./deposit-sheet";
import { PupilSheet } from "./pupil-sheet";

/** How far the pupils of a circle or class are, and where a teacher records what they recite (0061 FR-004). */
export function MemorisationPage({ unit }: { unit: string | null }) {
  return unit ? <Groups key={unit} unit={unit} /> : <PickUnit title={m.nav_memorisation()} />;
}

function Groups({ unit }: { unit: string }) {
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

const columns: DataColumn[] = [
  { label: m.thf_pupil(), main: true },
  { label: m.hafalan_juz(), width: "w-24", align: "right", hide: "@2xl" },
  { label: m.hafalan_verses(), width: "w-28", align: "right", hide: "@2xl" },
  { label: m.hafalan_goal(), width: "w-44", hide: "@3xl" },
  { label: m.thf_last(), width: "w-32", align: "right", strong: true },
];

type Opened = { pupil: string; view: "record" | "detail" };

function Standings({ unit, group }: { unit: string; group: Group }) {
  const client = useQueryClient();
  const [opened, open] = useState<Opened>();
  const query = useQuery({
    queryKey: keys.group(unit, group.id),
    queryFn: () => tahfizhApi.group(unit, group),
    gcTime: 0,
  });
  const pupil = query.data?.pupils.find(({ studentId }) => studentId === opened?.pupil);
  const close = () => open(undefined);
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
              columns={columns}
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
      {query.data && pupil && opened?.view === "record" && (
        <DepositSheet
          unit={unit}
          pupil={pupil}
          juz={query.data.juz}
          today={query.data.today}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: keys.progress(unit) });
            toast.success(m.thf_saved({ name: pupil.studentName }));
            close();
          }}
          onOpenPupil={() => open({ pupil: pupil.studentId, view: "detail" })}
          onClose={close}
        />
      )}
      {pupil && opened?.view === "detail" && (
        <PupilSheet
          unit={unit}
          student={{ id: pupil.studentId, name: pupil.studentName }}
          onClose={close}
        />
      )}
    </>
  );
}

const cellsOf = (pupil: PupilTahfizh, { today }: Pick<TahfizhProgress, "today">) => [
  <span key="pupil" className="flex min-w-0 flex-col gap-0.5">
    <span>{pupil.studentName}</span>
    <span className="text-sm font-normal text-muted-foreground tabular @2xl:hidden">
      {sumText(pupil)}
    </span>
  </span>,
  formatNumber(pupil.completeJuz),
  formatNumber(pupil.verses),
  pupil.goal
    ? m.hafalan_goal_by({
        count: formatNumber(pupil.goal.juz),
        date: shortPlainDay(pupil.goal.by),
      })
    : "–",
  agoText(pupil.last?.heardOn, today),
];
