import type { GraduationLine } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { GraduationCapIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";

import { keys, officeApi } from "../hooks/office-api";
import type { GraduationAccess } from "../model/access";
import { day } from "../model/letter";
import { GraduationDetail } from "./graduation-detail";
import { SetupSheet } from "./setup-sheet";
import { StateBadge } from "./state-badge";

/** Who graduated each school year, and their documents (spec 0043). `kelulusan` is the one that is open. */
export function GraduationPage({
  unit: scope,
  can,
}: {
  unit: string | null;
  can: GraduationAccess;
}) {
  const [asked, open] = useQueryState("kelulusan", parseAsString.withOptions({ history: "push" }));
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { unit: scope, id: asked, unitParameter },
    (a, b) => a.unit === b.unit && a.id === b.id,
  );
  const { unit, id } = page.shown;
  const stay = () => {
    if (!page.held) return;
    void open(page.held.id);
    if (page.held.unit !== scope) void setUnitParameter(page.held.unitParameter);
  };
  return (
    <>
      <LeaveGuard
        active={!!page.held}
        moved={page.moved}
        onStay={stay}
        onLeave={page.leave}
        title={m.grd_leave()}
        hint={m.grd_leave_hint()}
      />
      {!unit ? (
        <PickUnit title={m.nav_graduation()} />
      ) : id ? (
        <GraduationDetail
          key={`${unit} ${id}`}
          {...{ unit, id, can }}
          onDirty={page.hold}
          onBack={() => void open(null)}
        />
      ) : (
        <Years key={unit} unit={unit} canWrite={can.write} onOpen={(next) => void open(next)} />
      )}
    </>
  );
}

function Years({
  unit,
  canWrite,
  onOpen,
}: {
  unit: string;
  canWrite: boolean;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [adding, add] = useState(false);
  const query = useQuery({
    queryKey: keys.graduations(unit),
    queryFn: () => officeApi.graduations(unit),
  });
  const empty = query.data?.length === 0;
  const create = canWrite && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.ofc_graduation_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_graduation()} actions={!empty && create} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<GraduationCapIcon />}
                  title={m.ofc_graduations_empty()}
                  description={canWrite ? m.ofc_graduations_empty_hint() : undefined}
                  action={create}
                />
              ) : undefined
            }
          >
            {(items) => <YearList items={items} onOpen={onOpen} />}
          </ListState>
        </Card>
      </Block>
      {adding && (
        <SetupSheet
          unit={unit}
          onSaved={(g) => {
            void client.invalidateQueries({ queryKey: keys.graduations(unit) });
            toast.success(m.ofc_graduation_added());
            onOpen(g.id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}

const YearList = ({
  items,
  onOpen,
}: {
  items: readonly GraduationLine[];
  onOpen: (id: string) => void;
}) => (
  <DataList
    columns={[
      { label: m.ofc_school_year(), main: true },
      { label: m.ofc_decided_on(), width: "w-40", hide: "@lg" },
      { label: m.ofc_count(), width: "w-32", hide: "@md" },
      { label: m.ofc_state(), width: "w-48", strong: true },
    ]}
    rows={items.map((one) => ({
      key: one.id,
      onClick: () => onOpen(one.id),
      cells: [
        one.schoolYear,
        day(one.decidedOn),
        m.ofc_count_of({
          graduated: formatNumber(one.graduated),
          pupils: formatNumber(one.pupils),
        }),
        <StateBadge key="state" state={one.state} />,
      ],
    }))}
  />
);
