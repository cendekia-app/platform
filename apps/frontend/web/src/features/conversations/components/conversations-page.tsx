import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ChatsCircleIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { errorMessage } from "~/api/errors";
import { FamilyInboxRow } from "~/components/conversation/family-inbox-row";
import { ListState } from "~/components/directory/directory-card";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { conversationsApi, keys, type Talk } from "../hooks/conversations-api";
import { ContactSheet } from "./contact-sheet";
import { ConversationSheet } from "./conversation-sheet";

const talkKey = ({ studentId, guardianId }: Talk) => `${studentId} ${guardianId}`;

const icon = <ChatsCircleIcon />;

/** A homeroom teacher's conversations with guardians (0037). */
export function ConversationsPage({ unit }: { unit: string }) {
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const query = useQuery({
    queryKey: keys.list(unit),
    queryFn: () => conversationsApi.list(unit),
  });
  const [open, setOpen] = useState<Talk | "new">();
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const write = useMemo(
    () => (
      <Button variant="primary" onClick={() => setOpen("new")}>
        <PlusIcon aria-hidden />
        {m.conv_write()}
      </Button>
    ),
    [],
  );
  const empty = useMemo(
    () =>
      query.data?.items.length === 0 ? (
        <EmptyState icon={icon} title={m.conv_empty()} description={m.conv_empty_hint()} />
      ) : undefined,
    [query.data?.items.length],
  );
  const actions = useMemo(() => <span className="contents max-sm:hidden">{write}</span>, [write]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_conversations()} actions={actions} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage} empty={empty}>
            {({ items }) => (
              <ul className="@container divide-y divide-border p-1">
                {items.map((thread) => (
                  <FamilyInboxRow
                    key={talkKey(thread)}
                    name={thread.guardianName}
                    detail={m.inbox_pupil_class({
                      name: thread.studentName,
                      group: thread.classGroupName,
                    })}
                    when={formatDateTime(new Date(thread.lastAt), { timeZone: zone })}
                    onOpen={() => setOpen(thread)}
                  >
                    {thread.new && <Badge tone="info">{m.portal_new()}</Badge>}
                    {drafts[talkKey(thread)]?.trim() && <Badge>{m.conv_draft()}</Badge>}
                  </FamilyInboxRow>
                ))}
              </ul>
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
