import type { SelectionSession } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";

import { doneIn, sessionTime, stepName } from "../model/steps";

const columns: DataColumn[] = [
  { label: m.adm_session(), main: true },
  { label: m.adm_session_place(), width: "w-40", hide: "@2xl" },
  { label: m.adm_session_examiner(), width: "w-40", hide: "@3xl" },
  { label: m.adm_session_taken(), width: "w-28", hide: "@xl" },
  { label: m.adm_result(), width: "w-24", strong: true },
];

/** Sessions by day, with how full they are and how many results are in. */
export function SessionList({
  sessions,
  waves = false,
  onOpen,
}: {
  sessions: readonly SelectionSession[];
  /** Names the wave: an examiner may hold the same step of two waves on one day. */
  waves?: boolean;
  onOpen: (id: string) => void;
}) {
  return (
    <DataList
      columns={columns}
      rows={sessions.map((session) => ({
        key: session.id,
        onClick: () => onOpen(session.id),
        cells: [
          <span key="when" className="min-w-0">
            <span className="block truncate">{stepName(session.step)}</span>
            <span className="block font-normal text-muted-foreground">{sessionTime(session)}</span>
            {waves && (
              <span className="block truncate font-normal text-muted-foreground">
                {session.intakeName}
              </span>
            )}
          </span>,
          session.place,
          session.examinerName ?? "-",
          share(session.children.length, session.room),
          share(doneIn(session), session.children.length),
        ],
      }))}
    />
  );
}

const share = (part: number, whole: number) =>
  m.adm_papers_of({ seen: formatNumber(part), total: formatNumber(whole) });
