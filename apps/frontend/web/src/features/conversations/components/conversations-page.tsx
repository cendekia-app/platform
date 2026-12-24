import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ChatsCircleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { conversationsApi, keys, type Talk } from "../hooks/conversations-api";
import { ContactSheet } from "./contact-sheet";
import { ConversationSheet } from "./conversation-sheet";

const columns: DataColumn[] = [
  { label: m.conv_guardian(), main: true },
  { label: m.conv_child(), width: "w-48", hide: "@md" },
  { label: m.conv_class(), width: "w-24", hide: "@xl" },
  { label: m.conv_last(), width: "w-32" },
];

const talkKey = ({ studentId, guardianId }: Talk) => `${studentId} ${guardianId}`;

/** A homeroom teacher's conversations with guardians (0037). */
export function ConversationsPage({ unit }: { unit: string }) {
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const query = useQuery({
    queryKey: keys.list(unit),
    queryFn: () => conversationsApi.list(unit),
  });
  const [open, setOpen] = useState<Talk | "new">();
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const write = (
    <Button variant="primary" onClick={() => setOpen("new")}>
      <PlusIcon aria-hidden />
      {m.conv_write()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_conversations()}
        actions={<span className="contents max-sm:hidden">{write}</span>}
      />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 ? (
                <EmptyState
                  icon={<ChatsCircleIcon />}
                  title={m.conv_empty()}
                  description={m.conv_empty_hint()}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <DataList
                columns={columns}
                rows={items.map((thread) => ({
                  key: talkKey(thread),
                  cells: [
                    <span key="guardian" className="flex min-w-0 flex-col items-start gap-0.5">
                      <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <span className="font-medium">{thread.guardianName}</span>
                        {thread.new && <Badge tone="info">{m.portal_new()}</Badge>}
                      </span>
                      <span className="text-sm font-normal text-muted-foreground @md:hidden">
                        {thread.studentName}
                      </span>
                    </span>,
                    thread.studentName,
                    thread.classGroupName,
                    formatDate(new Date(thread.lastAt), { month: "short", timeZone: zone }),
                  ],
                  onClick: () => setOpen(thread),
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      <ActionDock>{write}</ActionDock>
      {open === "new" && (
        <ContactSheet unit={unit} onPick={setOpen} onClose={() => setOpen(undefined)} />
      )}
      {open && open !== "new" && (
        <ConversationSheet
          key={talkKey(open)}
          unit={unit}
          talk={open}
          text={drafts[talkKey(open)] ?? ""}
          onText={(text) => setDrafts((all) => ({ ...all, [talkKey(open)]: text }))}
          onClose={() => setOpen(undefined)}
        />
      )}
    </Page>
  );
}
