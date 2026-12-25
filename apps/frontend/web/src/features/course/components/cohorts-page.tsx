import type { CourseCohortRow } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon, UsersThreeIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { courseApi, keys } from "../hooks/course-api";
import { cohortStanding } from "../model/standing";
import { type CohortAccess, CohortPage } from "./cohort-page";
import { CohortSheet } from "./cohort-sheet";

/** The groups of the unit, or those a tutor teaches. `kelompok` is the open one (0065 UX-001). */
export function CohortsPage({ unit, can }: { unit: string | null; can: CohortAccess }) {
  const [cohort, open] = useQueryState("kelompok", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_course_cohorts()} />;
  if (cohort)
    return (
      <CohortPage key={cohort} {...{ unit, can, id: cohort }} onBack={() => void open(null)} />
    );
  return <Cohorts key={unit} {...{ unit, can }} onOpen={(id) => void open(id)} />;
}

const columns: DataColumn[] = [
  { label: m.crs_cohort(), main: true },
  { label: m.crs_next(), width: "w-32", hide: "@2xl" },
  { label: m.crs_learners(), width: "w-24", align: "right", hide: "@lg" },
  { label: m.lvo_status(), width: "w-32", align: "right", strong: true },
];

const placesText = ({ learners, places }: CourseCohortRow) =>
  places === undefined
    ? formatNumber(learners)
    : m.crs_places_of({ taken: formatNumber(learners), places: formatNumber(places) });

function Cohorts({
  unit,
  can,
  onOpen,
}: {
  unit: string;
  can: CohortAccess;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [adding, add] = useState(false);
  const cohorts = useQuery({
    queryKey: keys.cohorts(unit),
    queryFn: () => courseApi.cohorts(unit),
  });
  const programmes = useQuery({
    queryKey: keys.programmes(unit),
    queryFn: () => courseApi.programmes(unit),
  });
  const named = new Map(programmes.data?.items.map(({ id, name }) => [id, name]));
  const empty = cohorts.data?.items.length === 0;
  const open = can.manage && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.crs_cohort_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_course_cohorts()} actions={!empty && open} />
      <Block>
        <Card>
          <ListState
            query={cohorts}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<UsersThreeIcon />}
                  title={m.crs_cohorts_none()}
                  description={can.manage ? m.crs_cohorts_none_hint() : m.crs_cohorts_none_read()}
                  action={open || undefined}
                />
              ) : undefined
            }
          >
            {({ items, today }) => (
              <DataList
                columns={columns}
                rows={items.map((cohort) => {
                  const { name, tone } = cohortStanding(cohort, today);
                  return {
                    key: cohort.id,
                    onClick: () => onOpen(cohort.id),
                    cells: [
                      <span key="name" className="flex min-w-0 flex-col gap-0.5">
                        {cohort.name}
                        <span className="font-normal text-muted-foreground">
                          {named.get(cohort.programmeId)}
                        </span>
                      </span>,
                      cohort.next ? shortPlainDay(cohort.next) : "–",
                      placesText(cohort),
                      <Badge key="standing" tone={tone}>
                        {name()}
                      </Badge>,
                    ],
                  };
                })}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {adding && (
        <CohortSheet
          unit={unit}
          onSaved={(id) => {
            void client.invalidateQueries({ queryKey: keys.cohorts(unit) });
            toast.success(m.crs_cohort_opened());
            onOpen(id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}
