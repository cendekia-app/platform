import type { ClassLeaveNotice } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { EnvelopeSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { errorMessage } from "~/api/errors";
import { FamilyInboxRow } from "~/components/conversation/family-inbox-row";
import { ListState } from "~/components/directory/directory-card";
import { daySpan } from "~/lib/week";

import { classLeaves } from "../hooks/leave-api";
import { choiceLabel } from "../model/marks";
import { LeaveDetail } from "./leave-detail";

const icon = <EnvelopeSimpleIcon />;

/** What guardians said about absences: the days to check first, then the newest (0037 FR-015). */
export function LeavePage({ unit }: { unit: string }) {
  const query = useQuery({
    queryKey: ["attendance-leave", unit],
    queryFn: () => classLeaves(unit),
    gcTime: 0,
  });
  const [open, setOpen] = useState<ClassLeaveNotice>();
  const empty = useMemo(
    () =>
      query.data?.items.length === 0 ? (
        <EmptyState icon={icon} title={m.abs_empty()} description={m.abs_empty_hint()} />
      ) : undefined,
    [query.data?.items.length],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_absence_requests()} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage} empty={empty}>
            {({ items }) => (
              <ul className="@container divide-y divide-border p-1">
                {items.map((notice) => (
                  <FamilyInboxRow
                    key={notice.id}
                    name={m.inbox_pupil_class({
                      name: notice.studentName,
                      group: notice.classGroupName,
                    })}
                    detail={choiceLabel[notice.kind]()}
                    when={daySpan(notice.firstDay, notice.lastDay)}

                    onOpen={() => setOpen(notice)}
                  >
                    {notice.daysToCheck.length > 0 && <Badge tone="warning">{m.abs_check()}</Badge>}
                  </FamilyInboxRow>
                ))}
              </ul>
            )}
          </ListState>
        </Card>
      </Block>
      {open && <LeaveDetail unit={unit} notice={open} onClose={() => setOpen(undefined)} />}
    </Page>
  );
}
