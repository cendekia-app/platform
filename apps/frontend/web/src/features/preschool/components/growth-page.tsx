import type { ClassObservations, ObservedPupil } from "@cendekia/api-client/preschool";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { PlantIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import type { Semester } from "~/api/semesters";
import { ListState } from "~/components/directory/directory-card";
import { SemesterSelect } from "~/components/forms/semester-select";
import { useSemester } from "~/hooks/use-semester";
import { shortPlainDay } from "~/lib/day-text";

import { keys, preschoolApi } from "../hooks/preschool-api";
import { aspects, missingAspects, overlookedFirst } from "../model/aspects";
import { ClassPage } from "./class-page";
import { ObservationSheet } from "./observation-sheet";
import { ObservedPupilSheet } from "./observed-pupil-sheet";

/** The children of a class against the six aspects of development (0060 UX-005). */
export function GrowthPage({ unit }: { unit: string | null }) {
  return unit ? <Semesters key={unit} unit={unit} /> : <NoUnit />;
}

const NoUnit = () => (
  <ClassPage unit={null} title={m.nav_growth()}>
    {() => null}
  </ClassPage>
);

function Semesters({ unit }: { unit: string }) {
  const [asked, ask] = useQueryState("semester", parseAsString);
  const { query, items, semester } = useSemester(unit, asked);
  return (
    <ClassPage
      unit={unit}
      title={m.nav_growth()}
      picker={
        semester && (
          <SemesterSelect items={items} value={semester.id} onChange={(id) => void ask(id)} />
        )
      }
    >
      {({ group, today }) =>
        semester ? (
          <Growth
            key={`${group.id}:${semester.id}`}
            unit={unit}
            group={group}
            semester={semester}
            today={today}
          />
        ) : (
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => (
                <EmptyState title={m.grd_no_semester()} description={m.grd_no_semester_hint()} />
              )}
            </ListState>
          </Card>
        )
      }
    </ClassPage>
  );
}

type Props = {
  unit: string;
  group: { id: string; name: string };
  semester: Semester;
  today: string;
};

function Growth(props: Props) {
  const { unit, group, semester } = props;
  const query = useQuery({
    queryKey: keys.classGrowth(unit, group.id, semester.id),
    queryFn: () => preschoolApi.classGrowth(unit, group.id, semester.id),
    gcTime: 0,
  });
  if (query.data) return <Observed {...props} growth={query.data} />;
  return (
    <Card>
      <CardHeader icon={<PlantIcon />} title={group.name} />
      <ListState query={query} explain={errorMessage}>
        {() => null}
      </ListState>
    </Card>
  );
}

const columns: DataColumn[] = [
  { label: m.obs_child(), main: true },
  ...aspects.map(({ short }): DataColumn => ({
    label: short(),
    width: "w-20",
    align: "right",
    hide: "@3xl",
  })),
  { label: m.obs_last(), width: "w-36", align: "right", strong: true },
];

function Observed({ unit, group, semester, today, growth }: Props & { growth: ClassObservations }) {
  const client = useQueryClient();
  const [asking, ask] = useState<"new" | { child: string }>();
  const { pupils, canWrite } = growth;
  const writing = canWrite && semester.startsOn <= today;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.growth(unit) });
    toast.success(text);
  };
  const child =
    typeof asking === "object"
      ? pupils.find(({ studentId }) => studentId === asking.child)
      : undefined;
  return (
    <>
      <Card>
        <CardHeader
          icon={<PlantIcon />}
          title={group.name}
          description={semester.name}
          actions={
            writing &&
            pupils.length > 0 && (
              <Button
                variant="primary"
                className="pointer-coarse:min-h-11"
                onClick={() => ask("new")}
              >
                <PlusIcon aria-hidden />
                {m.obs_record()}
              </Button>
            )
          }
        />
        {pupils.length === 0 ? (
          <EmptyState title={m.gate_nobody()} />
        ) : (
          <DataList
            columns={columns}
            rows={overlookedFirst(pupils).map((pupil) => ({
              key: pupil.studentId,
              onClick: () => ask({ child: pupil.studentId }),
              cells: [
                <PupilCell key="pupil" pupil={pupil} />,
                ...aspects.map(({ key }) => formatNumber(pupil.counts[key])),
                pupil.lastObservedOn ? shortPlainDay(pupil.lastObservedOn) : "–",
              ],
            }))}
          />
        )}
      </Card>
      {asking === "new" && (
        <ObservationSheet
          unit={unit}
          pupils={pupils}
          today={today}
          onSaved={() => {
            settle(m.obs_saved());
            close();
          }}
          onClose={close}
        />
      )}
      {child && (
        <ObservedPupilSheet
          unit={unit}
          pupil={child}
          semester={semester}
          today={today}
          onChanged={settle}
          onClose={close}
        />
      )}
    </>
  );
}

/** The name, and below it what is still missing, so an empty aspect is seen on a phone too. */
function PupilCell({ pupil }: { pupil: ObservedPupil }) {
  const missing = missingAspects(pupil);
  return (
    <span className="flex min-w-0 flex-col gap-0.5">
      <span>{pupil.studentName}</span>
      {missing.length > 0 && (
        <span className="text-sm font-normal text-muted-foreground @3xl:hidden">
          {missing.length === aspects.length
            ? m.obs_never()
            : m.obs_missing({ aspects: missing.map(({ short }) => short()).join(", ") })}
        </span>
      )}
    </span>
  );
}
