import type { Announcement, ListAnnouncementsStatus } from "@cendekia/api-client/communication";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { MegaphoneIcon, PlusIcon } from "@phosphor-icons/react";
import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { announcementsApi, keys } from "../hooks/announcements-api";
import { audienceName, type Can } from "../model/announcement";
import { AnnouncementSheet } from "./announcement-sheet";
import { WriteSheet } from "./write-sheet";

const columns: DataColumn[] = [
  { label: m.ann_title(), main: true },
  { label: m.ann_for(), width: "w-36", hide: "@md" },
  { label: m.ann_author(), width: "w-44", hide: "@2xl" },
  { label: m.ann_date(), width: "w-32", hide: "@md" },
];

const empties: Record<ListAnnouncementsStatus, () => string> = {
  published: m.ann_empty,
  draft: m.ann_empty_draft,
  withdrawn: m.ann_empty_withdrawn,
};

/** What the school tells its staff and families (spec 0034). */
export function AnnouncementsPage({
  unit,
  school,
  can,
}: {
  unit: string | null;
  school: string;
  can: Can;
}) {
  if (unit) return <AnnouncementList unit={unit} school={school} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_announcements()} />
      <Block>
        <PageMessage>{m.ann_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function cells(row: Announcement, zone: ReturnType<typeof asTimeZone>) {
  return [
    <span key="title" className="flex min-w-0 flex-col">
      <span className="line-clamp-2 font-medium">{row.title}</span>
      <span className="line-clamp-1 text-sm font-normal text-muted-foreground">{row.body}</span>
      <span className="text-sm font-normal text-muted-foreground @md:hidden">
        {`${audienceName(row)} · ${formatDate(new Date(row.publishedAt ?? row.createdAt), { month: "short", timeZone: zone })}`}
      </span>
    </span>,
    audienceName(row),
    row.authorName ?? "",
    formatDate(new Date(row.publishedAt ?? row.createdAt), { timeZone: zone }),
  ];
}

function States({
  value,
  onChange,
}: {
  value: ListAnnouncementsStatus;
  onChange: (status: ListAnnouncementsStatus) => void;
}) {
  return (
    <div className="border-b p-4">
      <Segmented
        label={m.ann_states()}
        value={value}
        onChange={onChange}
        options={[
          { value: "published", label: m.ann_state_published() },
          { value: "draft", label: m.ann_state_draft() },
          { value: "withdrawn", label: m.ann_state_withdrawn() },
        ]}
      />
    </div>
  );
}

function NoAnnouncements({ status, write }: { status: ListAnnouncementsStatus; write: boolean }) {
  return (
    <EmptyState
      icon={<MegaphoneIcon />}
      title={empties[status]()}
      description={write && status === "published" ? m.ann_empty_hint() : undefined}
    />
  );
}

function AnnouncementList({ unit, school, can }: { unit: string; school: string; can: Can }) {
  const client = useQueryClient();
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const [status, show] = useState<ListAnnouncementsStatus>("published");
  const [open, setOpen] = useQueryState("id", parseAsString);
  const [writing, write] = useState<"new" | Announcement>();
  const query = useInfiniteQuery({
    queryKey: keys.list(unit, status),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => announcementsApi.list(unit, status, pageParam),
    getNextPageParam: (last) => last.nextCursor,
  });
  const rows = query.data?.pages.flatMap((page) => page.items) ?? [];
  const refresh = () => void client.invalidateQueries({ queryKey: keys.all(unit) });
  const add = can.write && (
    <Button variant="primary" onClick={() => write("new")}>
      <PlusIcon aria-hidden />
      {m.ann_write()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_announcements()}
        actions={add && <span className="contents max-sm:hidden">{add}</span>}
      />
      <Block>
        <Card>
          {can.write && <States value={status} onChange={show} />}
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && rows.length === 0 ? (
                <NoAnnouncements status={status} write={can.write} />
              ) : undefined
            }
          >
            {() => (
              <DataList
                columns={columns}
                rows={rows.map((row) => ({
                  key: row.id,
                  cells: cells(row, zone),
                  onClick: () => void setOpen(row.id),
                }))}
              />
            )}
          </ListState>
          {query.hasNextPage && (
            <div className="border-t p-4">
              <Button
                loading={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
                className="pointer-coarse:min-h-11"
              >
                {m.ann_more()}
              </Button>
            </div>
          )}
        </Card>
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {writing && (
        <WriteSheet
          unit={unit}
          can={can}
          draft={writing === "new" ? undefined : writing}
          onSaved={(saved) => {
            write(undefined);
            show("draft");
            refresh();
            void setOpen(saved.id);
          }}
          onClose={() => {
            write(undefined);
            refresh();
          }}
        />
      )}
      {open && !writing && (
        <AnnouncementSheet
          key={open}
          unit={unit}
          school={school}
          id={open}
          known={rows.find((row) => row.id === open)}
          canWrite={can.write}
          onEdit={write}
          onChanged={(message) => {
            toast.success(message);
            if (message === m.ann_published_done()) show("published");
            else void setOpen(null);
            refresh();
          }}
          onClose={() => void setOpen(null)}
        />
      )}
    </Page>
  );
}
