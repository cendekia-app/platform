import type { Intake, IntakeSessions } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { stepKeys, stepsApi } from "../hooks/steps-api";
import type { Access } from "../model/intake";
import { stepName } from "../model/steps";
import { SessionDialog } from "./session-dialog";
import { SessionList } from "./session-list";
import { SessionSheet } from "./session-sheet";

/** The sessions of a wave by day, and who still needs one (0059 FR-016). */
export function SessionsCard({
  unit,
  wave,
  can,
  onChanged,
}: {
  unit: string;
  wave: Intake;
  can: Access;
  onChanged: () => void;
}) {
  const [opened, open] = useState<string>();
  const [adding, add] = useState(false);
  const query = useQuery({
    queryKey: stepKeys.sessions(unit, wave.id),
    queryFn: () => stepsApi.sessions(unit, wave.id),
    gcTime: 0,
  });
  const all = query.data;
  const { items, unplaced } = all ?? { items: [], unplaced: [] };
  const left = unplaced.filter(({ children }) => children.length);
  const session = items.find(({ id }) => id === opened);
  const action = can.register && all && (
    <Button onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.adm_session_add()}
    </Button>
  );
  return (
    <Card>
      <CardHeader icon={false} title={m.adm_sessions()} actions={items.length > 0 && action} />
      {items.length > 0 && <StillWaiting left={left} />}
      <ListState
        query={query}
        explain={errorMessage}
        empty={all && !items.length ? <NoSessions action={action || undefined} /> : undefined}
      >
        {() => <SessionList sessions={items} onOpen={open} />}
      </ListState>
      {adding && (
        <SessionDialog
          unit={unit}
          wave={wave}
          step={left[0]?.step}
          online={can.online}
          onSaved={({ id }) => {
            add(false);
            toast.success(m.adm_session_saved());
            onChanged();
            // Next the office says who comes, so the new session opens.
            open(id);
          }}
          onClose={() => add(false)}
        />
      )}
      {all && session && (
        <SessionSheet
          unit={unit}
          session={session}
          planning={can.register ? { wave, all, online: can.online } : undefined}
          record={can.record}
          onChanged={onChanged}
          onClose={() => open(undefined)}
        />
      )}
    </Card>
  );
}

/** Children without a session in a step, so nobody is forgotten. */
function StillWaiting({ left }: { left: IntakeSessions["unplaced"] }) {
  if (!left.length) return null;
  return (
    <ul className="mx-5 mt-2 mb-1 flex flex-col gap-1 rounded-lg bg-warning-soft px-4 py-3 text-sm text-warning-ink">
      {left.map(({ step, children }) => (
        <li key={step}>
          {m.adm_session_left({ step: stepName(step), count: formatNumber(children.length) })}
        </li>
      ))}
    </ul>
  );
}

const NoSessions = ({ action }: { action: ReactNode }) => (
  <EmptyState
    title={m.adm_session_none()}
    description={action ? m.adm_session_none_hint() : undefined}
    action={action}
  />
);
