import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { HandHeartIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { inclusiveApi, keys } from "../hooks/inclusive-api";
import { type Planned, plannedOf, standings } from "../model/standing";
import { DraftSheet } from "./draft-sheet";
import { PupilPlansSheet } from "./pupil-plans-sheet";

/** The learning plans of the unit, for its special support teachers only (0064 FR-002). */
export function PlansPage({ unit }: { unit: string | null }) {
  return unit ? <Plans key={unit} unit={unit} /> : <PickUnit title={m.nav_learning_plans()} />;
}

const columns: DataColumn[] = [
  { label: m.lvo_pupil(), main: true },
  { label: m.inc_class(), width: "w-24", hide: "@lg" },
  { label: m.inc_review(), width: "w-32", hide: "@xl" },
  { label: m.lvo_status(), width: "w-40", align: "right", strong: true },
];

const isRefused = (error: unknown) => error instanceof ApiError && error.status === 403;

const rowOf = (pupil: Planned, onClick: () => void) => ({
  key: pupil.studentId,
  onClick,
  cells: [
    pupil.studentName,
    pupil.className,
    pupil.review ? shortPlainDay(pupil.review) : "",
    <Badge key="standing" tone={standings[pupil.standing].tone}>
      {standings[pupil.standing].name()}
    </Badge>,
  ],
});

function Plans({ unit }: { unit: string }) {
  const client = useQueryClient();
  const [asked, ask] = useState<"new" | { student: string }>();
  const query = useQuery({
    queryKey: keys.pupils(unit),
    queryFn: () => inclusiveApi.pupils(unit),
    gcTime: 0,
  });
  const list = query.data;
  const planned = plannedOf(list?.items ?? []);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
  };
  const add = list && list.items.length > 0 && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.inc_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_learning_plans()} actions={planned.length > 0 && add} />
      <Block>
        <Card>
          <CardHeader icon={<HandHeartIcon />} title={m.inc_pupils()} />
          {isRefused(query.error) ? (
            <EmptyState title={errorMessage(query.error)} description={m.inc_closed_hint()} />
          ) : (
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                list && planned.length === 0 ? (
                  <EmptyState
                    title={m.inc_none()}
                    description={m.inc_none_hint()}
                    action={add || undefined}
                  />
                ) : undefined
              }
            >
              {() => (
                <DataList
                  columns={columns}
                  rows={planned.map((pupil) =>
                    rowOf(pupil, () => ask({ student: pupil.studentId })),
                  )}
                />
              )}
            </ListState>
          )}
        </Card>
      </Block>
      {asked === "new" && list && (
        <DraftSheet
          unit={unit}
          today={list.today}
          pupils={list.items.filter(({ making, review }) => !making && !review)}
          onSaved={(student) => {
            settle(m.inc_saved());
            ask({ student });
          }}
          onClose={() => ask(undefined)}
        />
      )}
      {typeof asked === "object" && (
        <PupilPlansSheet
          unit={unit}
          student={asked.student}
          onSaved={settle}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}
