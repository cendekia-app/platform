import type { ClassTeaching } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ChalkboardTeacherIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";

import { keys, subjectsApi } from "../hooks/subjects-api";
import { teachers } from "../model/subject";
import { TeachingSheet } from "./teaching-sheet";

const columns: DataColumn[] = [
  { label: m.tch_class(), main: true },
  { label: m.tch_subjects(), width: "w-40", strong: true },
  { label: m.tch_teachers(), width: "w-32", hide: "@xl" },
];

/** Who teaches which subject in each class of a school year (spec 0033 FR-002). */
export function TeachingPage({ unit, canSave }: { unit: string | null; canSave: boolean }) {
  if (unit) return <Classes unit={unit} canSave={canSave} />;
  return (
    <Page>
      <PageHeader title={m.nav_teaching_assignments()} />
      <Block>
        <PageMessage>{m.sub_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function Classes({ unit, canSave }: { unit: string; canSave: boolean }) {
  const client = useQueryClient();
  const [picked, pick] = useQueryState("tahun", parseAsString);
  const [editing, edit] = useState<ClassTeaching>();
  const years = useQuery({
    queryKey: ["academic", unit, "years"],
    queryFn: () => subjectsApi.years(unit),
  });
  const all = years.data ?? [];
  const year =
    all.find(({ id }) => id === picked) ?? all.find((y) => y.status === "active") ?? all[0];
  const classes = useQuery({
    queryKey: keys.teaching(unit, year?.id),
    queryFn: () => subjectsApi.teaching(unit, year?.id ?? ""),
    enabled: !!year,
  });
  const refresh = () => void client.invalidateQueries({ queryKey: keys.teaching(unit, year?.id) });
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_teaching_assignments()} />
      <Block>
        <Card>
          {year && (
            <Toolbar
              inset
              className="border-b"
              filters={
                <Select
                  aria-label={m.tch_year()}
                  className="w-44"
                  value={year.id}
                  onValueChange={(id) => void pick(id)}
                  options={all.map(({ id, name }) => ({ value: id, label: name }))}
                />
              }
            />
          )}
          <ListState
            query={years}
            explain={errorMessage}
            empty={
              years.data && !year ? (
                <EmptyState title={m.grd_no_semester()} description={m.grd_no_semester_hint()} />
              ) : undefined
            }
          >
            {() => (
              <ListState
                query={classes}
                explain={errorMessage}
                empty={
                  classes.data?.length === 0 ? (
                    <EmptyState
                      icon={<ChalkboardTeacherIcon />}
                      title={m.tch_no_classes()}
                      description={m.tch_no_classes_hint()}
                    />
                  ) : undefined
                }
              >
                {(rows) => (
                  <DataList
                    columns={columns}
                    rows={rows.map((row) => ({
                      key: row.classGroupId,
                      cells: cells(row),
                      ...(canSave ? { onClick: () => edit(row) } : {}),
                    }))}
                  />
                )}
              </ListState>
            )}
          </ListState>
        </Card>
      </Block>
      {editing && year && (
        <TeachingSheet
          unit={unit}
          year={year.id}
          row={editing}
          others={(classes.data ?? []).filter(
            (c) => c.classGroupId !== editing.classGroupId && c.items.length > 0,
          )}
          onSaved={(saved) => {
            edit(undefined);
            toast.success(m.tch_saved({ name: saved.classGroupName }));
            refresh();
          }}
          onClose={() => {
            edit(undefined);
            refresh();
          }}
        />
      )}
    </Page>
  );
}

function cells(row: ClassTeaching) {
  const count = row.items.length;
  return [
    <span key="name" className="flex min-w-0 items-center gap-2">
      <span>{row.classGroupName}</span>
      <Tag>{row.gradeLevelName}</Tag>
    </span>,
    count ? (
      m.tch_count({ count: formatNumber(count) })
    ) : (
      <span key="none" className="text-warning-ink">
        {m.tch_none()}
      </span>
    ),
    count ? m.tch_people({ count: formatNumber(teachers(row)) }) : "–",
  ];
}
