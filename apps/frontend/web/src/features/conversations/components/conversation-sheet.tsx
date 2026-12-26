import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { MessageForm } from "~/components/conversation/message-form";
import { MessageList } from "~/components/conversation/message-list";
import { ListState } from "~/components/directory/directory-card";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { conversationsApi, keys, type Talk } from "../hooks/conversations-api";

/** Asks again while the conversation is open, so an answer appears without a reload. */
const askAgain = 30_000;

export function ConversationSheet({
  unit,
  talk,
  text,
  onText,
  onClose,
}: {
  unit: string;
  talk: Talk;
  /** What the teacher has typed; the page keeps it when the sheet closes. */
  text: string;
  onText: (text: string) => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const query = useInfiniteQuery({
    queryKey: keys.one(unit, talk),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => conversationsApi.messages(unit, talk, pageParam),
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: askAgain,
  });
  const { mutate: shown } = useMutation({
    mutationFn: (until: string) => conversationsApi.showed(unit, talk, until),
    onSuccess: () => client.invalidateQueries({ queryKey: keys.list(unit) }),
  });
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{talk.guardianName}</SheetTitle>
          <SheetDescription>{m.conv_about({ name: talk.studentName })}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {({ pages }) => (
              <MessageList
                side="teacher"
                other={talk.guardianName}
                messages={pages.flatMap((page) => page.items)}
                readAt={query.dataUpdatedAt}
                timeZone={zone}
                onShown={shown}
                older={
                  query.hasNextPage && (
                    <Button
                      className="mb-4 pointer-coarse:min-h-11"
                      loading={query.isFetchingNextPage}
                      onClick={() => void query.fetchNextPage()}
                    >
                      {m.msg_older()}
                    </Button>
                  )
                }
              />
            )}
          </ListState>
        </SheetBody>
        {query.data && !query.isError && (
          <SheetFooter>
            <MessageForm
              text={text}
              onText={onText}
              hint={m.conv_hint()}
              send={(key, body) => conversationsApi.send(unit, talk, key, body)}
              onSent={() => void client.invalidateQueries({ queryKey: keys.all(unit) })}
            />
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
