import type { ClassLeaveNotice } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { EnvelopeSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { daySpan } from "~/lib/week";

import { classLeaves } from "../hooks/leave-api";
import { choiceLabel } from "../model/marks";
import { LeaveDetail } from "./leave-detail";

const columns: DataColumn[] = [
  { label: m.abs_pupil(), main: true },
  { label: m.nav_classes(), width: "w-24", hide: "@xl" },
  { label: m.abs_kind(), width: "w-20", hide: "@md" },
  { label: m.abs_days(), width: "w-44", hide: "@md" },
  { label: m.abs_status(), width: "w-32", align: "right", strong: true },
];

/** What guardians said about absences: the days to check first, then the newest (0037 FR-015). */
export function LeavePage({ unit }: { unit: string }) {
  const query = useQuery({
    queryKey: ["attendance-leave", unit],
    queryFn: () => classLeaves(unit),
    gcTime: 0,
  });
  const [open, setOpen] = useState<ClassLeaveNotice>();
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_absence_requests()} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 ? (
                <EmptyState
                  icon={<EnvelopeSimpleIcon />}
                  title={m.abs_empty()}
                  description={m.abs_empty_hint()}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <DataList
                columns={columns}
                rows={items.map((notice) => {
                  const kind = choiceLabel[notice.kind]();
                  const days = daySpan(notice.firstDay, notice.lastDay);
                  return {
                    key: notice.id,
                    onClick: () => setOpen(notice),
                    cells: [
                      <span key="pupil" className="flex min-w-0 flex-col gap-0.5">
                        <span className="font-medium">{notice.studentName}</span>
                        <span className="text-sm font-normal text-muted-foreground @md:hidden">
                          {m.leave_line({ kind, days })}
                        </span>
                      </span>,
                      notice.classGroupName,
                      kind,
                      days,
                      notice.daysToCheck.length > 0 ? (
                        <Badge key="status" tone="warning">
                          {m.abs_check()}
                        </Badge>
                      ) : (
                        "–"
                      ),
                    ],
                  };
                })}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {open && <LeaveDetail unit={unit} notice={open} onClose={() => setOpen(undefined)} />}
    </Page>
  );
}
