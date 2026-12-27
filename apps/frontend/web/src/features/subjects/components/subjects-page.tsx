import type { Subject } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { BookOpenIcon, ListPlusIcon, PlusIcon } from "@phosphor-icons/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import { keys, subjectsApi } from "../hooks/subjects-api";
import { categories, matching, nextPosition, reportings } from "../model/subject";
import { SubjectSheet } from "./subject-sheet";

type Access = { create: boolean; update: boolean };

const columns: DataColumn[] = [
  { label: m.sub_name(), main: true },
  { label: m.sub_group(), width: "w-32", hide: "@xl" },
  { label: m.sub_reporting(), width: "w-40", hide: "@2xl" },
  { label: m.sub_status(), width: "w-28", strong: true },
];

/** The subjects of a school in report order (spec 0033 FR-001). */
export function SubjectsPage({ unit, can }: { unit: string | null; can: Access }) {
  if (unit) return <SubjectList unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_subjects()} />
      <Block>
        <PageMessage>{m.sub_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function SubjectList({ unit, can }: { unit: string; can: Access }) {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: keys.subjects(unit),
    queryFn: () => subjectsApi.list(unit),
  });
  const [term, search] = useState("");
  const [editing, edit] = useState<"new" | Subject>();
  const rows = query.data ?? [];
  const preset = useMutation({
    mutationFn: () => subjectsApi.preset(unit),
    onSuccess: (next) => {
      const added = next.length - rows.length;
      toast.success(
        added > 0 ? m.sub_preset_done({ count: formatNumber(added) }) : m.sub_preset_none(),
      );
      client.setQueryData(keys.subjects(unit), next);
    },
    onError: (error) => toast.error(errorMessage(error)),
  });
  const none = query.data?.length === 0;
  const fill = can.create && (
    <Button
      variant={none ? "primary" : "secondary"}
      loading={preset.isPending}
      onClick={() => preset.mutate()}
    >
      <ListPlusIcon aria-hidden />
      {m.sub_preset()}
    </Button>
  );
  const add = can.create && query.data && (
    <Button variant={none ? "secondary" : "primary"} onClick={() => edit("new")}>
      <PlusIcon aria-hidden />
      {m.sub_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_subjects()}
        actions={
          rows.length > 0 && (
            <>
              {fill}
              {add && <span className="contents max-sm:hidden">{add}</span>}
            </>
          )
        }
      />
      <Block>
        <Card>
          {rows.length > 0 && (
            <Toolbar
              inset
              className="border-b"
              search={term}
              onSearch={search}
              placeholder={m.sub_search()}
            />
          )}
          <ListState
            query={query}
            explain={errorMessage}
            empty={none ? <NoSubjects create={can.create} fill={fill} add={add} /> : undefined}
          >
            {(all) => (
              <DataList
                columns={columns}
                empty={m.sub_no_match()}
                rows={matching(all, term).map((row) => ({
                  key: row.id,
                  cells: cells(row),
                  onClick: can.update ? () => edit(row) : undefined,
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {add && rows.length > 0 && <ActionDock>{add}</ActionDock>}
      {editing && (
        <Editor unit={unit} editing={editing} rows={rows} close={() => edit(undefined)} />
      )}
    </Page>
  );
}

function NoSubjects({ create, fill, add }: { create: boolean; fill: ReactNode; add: ReactNode }) {
  return (
    <EmptyState
      icon={<BookOpenIcon />}
      title={m.sub_empty()}
      description={create ? m.sub_empty_hint() : undefined}
      action={
        create ? (
          <div className="flex flex-wrap justify-center gap-2">
            {fill}
            {add}
          </div>
        ) : undefined
      }
    />
  );
}

function Editor({
  unit,
  editing,
  rows,
  close,
}: {
  unit: string;
  editing: "new" | Subject;
  rows: Subject[];
  close: () => void;
}) {
  const client = useQueryClient();
  const leave = () => {
    close();
    void client.invalidateQueries({ queryKey: keys.subjects(unit) });
  };
  return (
    <SubjectSheet
      unit={unit}
      subject={editing === "new" ? undefined : editing}
      position={nextPosition(rows)}
      onSaved={() => {
        toast.success(editing === "new" ? m.sub_added() : m.sub_saved());
        leave();
      }}
      onClose={leave}
    />
  );
}

function cells(row: Subject) {
  return [
    <span key="name" className="flex min-w-0 items-center gap-2">
      <span className="min-w-0">{row.name}</span>
      <Tag>{row.code}</Tag>
    </span>,
    categories[row.category](),
    reportings[row.reporting].label(),
    <Badge key="state" tone={row.archived ? "neutral" : "success"}>
      {row.archived ? m.sub_archived() : m.sub_active()}
    </Badge>,
  ];
}
