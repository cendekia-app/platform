import type { StaffLeave } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState, Pager } from "~/components/directory/directory-card";
import { usePages } from "~/hooks/use-pages";

import { hrApi, keys } from "../hooks/hr-api";
import { leaveTable, stateLabel } from "../model/leave";
import { LeaveList } from "./leave-list";

type Filter = "requested" | "approved" | "all";

/** Everybody's leave. It opens on what waits for a decision. */
export function AllLeave({ unit, onOpen }: { unit: string; onOpen: (leave: StaffLeave) => void }) {
  const [filter, choose] = useState<Filter>("requested");
  const pages = usePages();
  const state = filter === "all" ? undefined : filter;
  const query = useQuery({
    queryKey: [...keys.leaves(unit), filter, pages.cursor],
    queryFn: () => hrApi.leaves(unit, state, pages.cursor),
    // Why somebody is away leaves memory with the screen.
    gcTime: 0,
  });
  const { data } = query;
  return (
    <Block>
      <Card>
        <Toolbar<Filter>
          inset
          className="border-b"
          status={{
            label: m.hr_state(),
            value: filter,
            onChange: (next) => {
              pages.first();
              choose(next);
            },
            options: [
              { value: "requested", label: stateLabel.requested() },
              { value: "approved", label: stateLabel.approved() },
              { value: "all", label: m.hr_all() },
            ],
          }}
          filters={
            !!data?.items.length && (
              <ExportMenu
                subject={m.hr_leave_subject()}
                table={async () =>
                  leaveTable(await allPages((next) => hrApi.leaves(unit, state, next)))
                }
              />
            )
          }
        />
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            data?.items.length === 0 ? (
              <EmptyState
                title={filter === "requested" ? m.hr_leave_none_waiting() : m.hr_leave_none_like()}
              />
            ) : undefined
          }
        >
          {({ items }) => <LeaveList named {...{ items, onOpen }} />}
        </ListState>
        <Pager {...pages.pager(data?.nextCursor)} />
      </Card>
    </Block>
  );
}
