import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CalendarCheckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { stepKeys, stepsApi } from "../hooks/steps-api";
import { SessionList } from "./session-list";
import { SessionSheet } from "./session-sheet";

/** The sessions a teacher holds. It is all they see of the intake (0059 FR-018). */
export function MySessionsPage({ unit, canRecord }: { unit: string | null; canRecord: boolean }) {
  if (!unit) return <PickUnit title={m.nav_my_sessions()} />;
  return <Mine unit={unit} canRecord={canRecord} />;
}

function Mine({ unit, canRecord }: { unit: string; canRecord: boolean }) {
  const [opened, open] = useState<string>();
  const query = useQuery({
    queryKey: stepKeys.mine(unit),
    queryFn: () => stepsApi.mine(unit),
    gcTime: 0,
  });
  const session = query.data?.find(({ id }) => id === opened);
  return (
    <Page>
      <PageHeader title={m.nav_my_sessions()} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.length === 0 ? (
                <EmptyState
                  icon={<CalendarCheckIcon />}
                  title={m.adm_session_examiner_you()}
                  description={m.adm_session_examiner_you_hint()}
                />
              ) : undefined
            }
          >
            {(sessions) => <SessionList waves sessions={sessions} onOpen={open} />}
          </ListState>
        </Card>
      </Block>
      {session && (
        <SessionSheet
          unit={unit}
          session={session}
          record={canRecord}
          onChanged={() => void query.refetch()}
          onClose={() => open(undefined)}
        />
      )}
    </Page>
  );
}
