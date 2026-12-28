import type { GuardianMessage } from "@cendekia/api-client/communication";
import type { TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { type ReactNode, useEffect } from "react";

import { isHeld, messageTime, newestFromOther, type Side } from "~/lib/conversation";

const scrollHere = (row: HTMLLIElement | null) => row?.scrollIntoView({ block: "end" });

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
      <ol className="flex flex-col gap-3">
        {messages.toReversed().map((message, at) => {
          const own = message.author === side;
          return (
            <li
              key={message.id}
              ref={at === messages.length - 1 ? scrollHere : undefined}
              className={cn(
                "flex max-w-11/12 flex-col gap-1",
                own ? "items-end self-end" : "items-start self-start",
              )}
            >
              <span className="sr-only">{own ? m.msg_you() : other}</span>
              <p
                className={cn(
                  "rounded-xl border px-3.5 py-2.5 wrap-anywhere whitespace-pre-line",
                  own ? "border-transparent bg-primary-soft" : "border-border-strong bg-muted",
                )}
              >
                {message.body}
              </p>
              <span className="text-xs text-muted-foreground tabular">
                {isHeld(message, readAt)
                  ? m.msg_held({ time: messageTime(message.reachesAt, timeZone) })
                  : messageTime(message.reachesAt, timeZone)}
              </span>
            </li>
          );
        })}
      </ol>
    </>
  );
}
