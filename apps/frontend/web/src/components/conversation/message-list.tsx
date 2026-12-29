import type { GuardianMessage } from "@cendekia/api-client/communication";
import type { TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { MessageThread } from "@cendekia/ui/components/message-thread";
import { type ReactNode, useEffect } from "react";

import { isHeld, messageTime, newestFromOther, type Side } from "~/lib/conversation";

/** The messages of one conversation, the newest at the bottom, as a phone shows them. */
export function MessageList({
  side,
  other,
  messages,
  readAt,
  timeZone,
  older,
  onShown,
}: {
  side: Side;
  /** The name of the person on the other side. */
  other: string;
  /** Newest first, as the server sends them. */
  messages: readonly GuardianMessage[];
  /** When the messages were read from the server, in milliseconds. */
  readAt: number;
  timeZone: TimeZone;
  /** The way to earlier messages. */
  older?: ReactNode;
  /** Called with the time of the newest message of the other side once it is on the screen. */
  onShown: (until: string) => void;
}) {
  const until = newestFromOther(messages, side);
  useEffect(() => {
    if (until) onShown(until);
  }, [until, onShown]);
  if (messages.length === 0) return <p className="text-sm text-muted-foreground">{m.msg_none()}</p>;
  return (
    <>
      {older}
      <MessageThread
        messages={messages.toReversed().map((message) => {
          const own = message.author === side;
          const time = messageTime(message.reachesAt, timeZone);
          return {
            id: message.id,
            own,
            from: own ? m.msg_you() : other,
            text: message.body,
            time: isHeld(message, readAt) ? m.msg_held({ time }) : time,
          };
        })}
      />
    </>
  );
}
