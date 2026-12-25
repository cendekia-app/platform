import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { parseAsString, useQueryStates } from "nuqs";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { SemesterSelect } from "~/components/forms/semester-select";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";
import { useSemester } from "~/hooks/use-semester";

import { BookList } from "./book-list";
import { ScorePage, type ScoreAccess } from "./score-page";

const parameters = { semester: parseAsString, rombel: parseAsString, mapel: parseAsString };

/**
 * Scores per class and subject (spec 0033). A teacher lands on what they teach, everyone else picks a class. The open
 * subject lives in the URL, and scores that are not saved keep the page where it is until the person decides.
 */
export function GradebookPage({
  unit: scope,
  teaches,
  can,
  beside,
  onPlan,
}: {
  unit: string | null;
  /** Whether the person fills in scores themselves. */
  teaches: boolean;
  can: ScoreAccess;
  /** What another module knows of a pupil in a semester, shown beside a narrative. */
  beside?: BesideIn;
  /** Opens who teaches what, for those who may set it. */
  onPlan?: () => void;
}) {
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { ...asked, unit: scope, unitParameter },
    (a, b) => a.unit === b.unit && a.mapel === b.mapel && a.semester === b.semester,
  );
  const { unit, semester, rombel, mapel } = page.shown;
  const stay = () => {
    if (!page.held) return;
    void ask({ semester, rombel, mapel });
    if (unit !== scope) void setUnitParameter(page.held.unitParameter);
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
      {unit ? (
        <Scores
          key={unit}
          unit={unit}
          teaches={teaches}
          can={can}
          beside={beside}
          asked={{ semester, rombel, mapel }}
          onGo={(next) => void ask(next)}
          onDirty={page.hold}
          onPlan={onPlan}
        />
      ) : (
        <PickUnit title={m.nav_gradebook()} />
      )}
    </>
  );
}

type BesideIn = (unit: string, pupil: string, semester: string) => ReactNode;
type Asked = { semester: string | null; rombel: string | null; mapel: string | null };

function Scores({
  unit,
  teaches,
  can,
  beside,
  asked,
  onGo,
  onDirty,
  onPlan,
}: {
  unit: string;
  teaches: boolean;
  can: ScoreAccess;
  beside?: BesideIn;
  asked: Asked;
  onGo: (next: Partial<Asked>) => void;
  onDirty: (dirty: boolean) => void;
  onPlan?: () => void;
}) {
  const { query, items, semester } = useSemester(unit, asked.semester);
  if (semester && asked.mapel)
    return (
      <ScorePage
        key={`${semester.id}:${asked.mapel}`}
        unit={unit}
        semester={semester}
        teaching={asked.mapel}
        can={can}
        beside={beside && ((pupil) => beside(unit, pupil, semester.id))}
        onDirty={onDirty}
        onBack={() => onGo({ mapel: null })}
      />
    );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_gradebook()} />
      <Block>
        {semester ? (
          <BookList
            key={semester.id}
            unit={unit}
            semester={semester.id}
            teaches={teaches}
            classGroup={asked.rombel}
            picker={
              <SemesterSelect
                items={items}
                value={semester.id}
                onChange={(id) => onGo({ semester: id, rombel: null })}
              />
            }
            onClass={(id) => onGo({ rombel: id })}
            onOpen={(id) => onGo({ semester: semester.id, mapel: id })}
            onPlan={onPlan}
          />
        ) : (
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => (
                <EmptyState title={m.grd_no_semester()} description={m.grd_no_semester_hint()} />
              )}
            </ListState>
          </Card>
        )}
      </Block>
    </Page>
  );
}
