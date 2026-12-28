import type { PreschoolClass } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { parseAsIsoDate, parseAsString, useQueryStates } from "nuqs";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";

import { keys, preschoolApi } from "../hooks/preschool-api";

type Opened = {
  unit: string;
  group: PreschoolClass;
  day: string;
  today: string;
  /** Told whether leaving now would lose what was typed. */
  onDirty: (dirty: boolean) => void;
};
type Props = {
  unit: string | null;
  title: string;
  /** The page is about one day, so it offers the day. */
  dated?: boolean;
  /** Further choices beside the class. */
  picker?: ReactNode;
  children: (opened: Opened) => ReactNode;
};

/** The class the page is about and, where it matters, the day. Both live in the URL. */
export function ClassPage({ unit, title, ...rest }: Props) {
  return unit ? (
    <Opening key={unit} unit={unit} title={title} {...rest} />
  ) : (
    <PickUnit title={title} />
  );
}

const parameters = { kelas: parseAsString, tanggal: parseAsIsoDate };

function Opening({ unit: scope, title, dated, picker, children }: Props & { unit: string }) {
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { ...asked, unit: scope, unitParameter },
    (a, b) =>
      a.unit === b.unit && a.kelas === b.kelas && a.tanggal?.getTime() === b.tanggal?.getTime(),
  );
  const { unit, kelas, tanggal } = page.shown;
  const query = useQuery({
    queryKey: keys.classes(unit),
    queryFn: () => preschoolApi.classes(unit),
  });
  const { items = [], today = "" } = query.data ?? {};
  const group = items.find(({ id }) => id === kelas) ?? items[0];
  const day = tanggal?.toISOString().slice(0, 10) ?? today;
  const stay = () => {
    if (!page.held) return;
    void ask({ kelas, tanggal });
    if (unit !== scope) void setUnitParameter(page.held.unitParameter);
  };
  return (
    <Page className="wrap-anywhere">
      <LeaveGuard
        active={!!page.held}
        moved={page.moved}
        onStay={stay}
        onLeave={page.leave}
        title={m.note_leave()}
        hint={m.grd_leave_hint()}
      />
      <PageHeader
        title={title}
        actions={
          group && (
            <>
              {picker}
              {items.length > 1 && (
                <Select
                  aria-label={m.gate_class()}
                  className="w-32"
                  value={group.id}
                  onValueChange={(id) => void ask({ kelas: id })}
                  options={items.map(({ id, name }) => ({ value: id, label: name }))}
                />
              )}
              {dated && (
                <DatePicker
                  label={m.gate_day()}
                  value={day}
                  today={today}
                  max={today}
                  onChange={(next) =>
                    void ask({ tanggal: next ? new Date(`${next}T00:00:00Z`) : null })
                  }
                />
              )}
            </>
          )
        }
      />
      <Block className="grid gap-3">
        {group ? (
          children({ unit, group, day, today, onDirty: page.hold })
        ) : (
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => <EmptyState title={m.gate_no_class()} description={m.gate_no_class_hint()} />}
            </ListState>
          </Card>
        )}
      </Block>
    </Page>
  );
}
