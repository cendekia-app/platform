import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { hrApi } from "../hooks/hr-api";
import { hierarchy, type StaffBranch } from "../model/credentials";
import { positionsOf } from "../model/employee";

type OpenFile = { current: Set<string>; onOpen: (id: string) => void };

export function StaffChart({ unit, on, ...files }: OpenFile & { unit: string; on: string }) {
  const query = useQuery({
    queryKey: ["hr", unit, "chart", on],
    queryFn: () => hrApi.chart(unit, on),
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {({ items }) => {
        if (!items.length) return <EmptyState title={m.hr_no_positions()} />;
        const { teams, unassigned } = hierarchy(items);
        return (
          <>
            {teams.length > 0 && <Branches nodes={teams} {...files} />}
            {unassigned.length > 0 && (
              <section
                aria-labelledby="unassigned-heading"
                className={teams.length ? "border-t" : undefined}
              >
                <div className="px-4 pt-4">
                  <h2 id="unassigned-heading" className="text-sm font-semibold">
                    {m.hr_no_superior()}
                  </h2>
                  <p className="mt-1 text-sm text-muted-foreground">{m.hr_set_superior()}</p>
                </div>
                <Branches nodes={unassigned} {...files} />
              </section>
            )}
          </>
        );
      }}
    </ListState>
  );
}

function Branches({
  nodes,
  parent,
  depth = 0,
  ...files
}: OpenFile & { nodes: StaffBranch[]; parent?: string; depth?: number }) {
  return (
    <ul
      aria-label={parent ? m.hr_reports_to({ name: parent }) : undefined}
      className={
        depth === 0 ? "p-1.5" : depth <= 4 ? "ms-4 border-s ps-2 sm:ms-6 sm:ps-3" : "border-s"
      }
    >
      {nodes.map(({ person, reports }) => {
        const label = (
          <>
            <span className="font-medium">{person.name}</span>
            <span className="text-muted-foreground">{positionsOf(person)}</span>
          </>
        );
        return (
          <li key={person.staffId}>
            {files.current.has(person.staffId) ? (
              <button
                type="button"
                onClick={() => files.onOpen(person.staffId)}
                className="flex min-h-11 w-full flex-col items-start rounded-lg px-2.5 py-2.5 text-start text-sm hover:bg-subtle focus-visible:shadow-focus"
              >
                {label}
              </button>
            ) : (
              <div className="flex flex-col px-2.5 py-2.5 text-sm">{label}</div>
            )}
            {reports.length > 0 && (
              <Branches nodes={reports} parent={person.name} depth={depth + 1} {...files} />
            )}
          </li>
        );
      })}
    </ul>
  );
}
