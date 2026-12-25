import type { SchoolYear } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { GraduationCapIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { PageMessage } from "~/components/states/page-message";

import { rolloverApi } from "../hooks/rollover-api";
import type { Access } from "../model/access";
import { currentView, nextName } from "../model/plan";
import { PlanView } from "./plan-view";

/** Kenaikan Kelas: the school's move from the running year to the next, from first draft to the opened year. */
export function RolloverPage({ unit, can }: { unit: string | null; can: Access }) {
  if (unit) return <Overview unit={unit} can={can} />;
  return (
    <Frame>
      <PageMessage>{m.fee_choose()}</PageMessage>
    </Frame>
  );
}

function Frame({ children }: { children: ReactNode }) {
  return (
    <Page>
      <PageHeader title={m.nav_promotion()} />
      <Block>{children}</Block>
    </Page>
  );
}

function Overview({ unit, can }: { unit: string; can: Access }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const overview = useQuery({
    queryKey: ["rollover", unit, "overview"],
    queryFn: () => rolloverApi.overview(unit),
  });
  if (!overview.data)
    return (
      <Frame>
        <Card>
          <ListState query={overview} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Frame>
    );
  const view = currentView(overview.data.years, overview.data.plans, today);
  if (view.kind === "plan") return <PlanView key={view.id} unit={unit} id={view.id} can={can} />;
  return (
    <Frame>
      {view.kind === "none" ? (
        <PageMessage description={m.roll_no_year_next()}>{m.roll_no_year()}</PageMessage>
      ) : (
        <Start unit={unit} year={view.year} allowed={can.create} />
      )}
    </Frame>
  );
}

function Start({ unit, year, allowed }: { unit: string; year: SchoolYear; allowed: boolean }) {
  const cache = useQueryClient();
  const start = useCommand<void, unknown>({
    send: (key) => rolloverApi.start(unit, year.id, key),
    done: () => void cache.invalidateQueries({ queryKey: ["rollover", unit, "overview"] }),
  });
  if (!allowed)
    return (
      <PageMessage icon={<GraduationCapIcon />} description={m.roll_start_wait_next()}>
        {m.roll_start_wait()}
      </PageMessage>
    );
  return (
    <Card>
      <EmptyState
        icon={<GraduationCapIcon />}
        title={m.roll_start({ next: nextName(year.name) })}
        description={m.roll_start_about()}
        action={
          <>
            <Button variant="primary" loading={start.busy} onClick={() => start.run()}>
              {m.roll_start_action()}
            </Button>
            <Failure text={start.failure} />
          </>
        }
      />
    </Card>
  );
}
