import { cn } from "../lib/utils";

const scrollHere = (row: HTMLLIElement | null) => row?.scrollIntoView({ block: "end" });

export type ThreadMessage = {
  id: string;
  /** Written by the side that reads this screen. */
  own: boolean;
  /** Who wrote it, for screen readers; the side of the bubble says it to everyone else. */
  from: string;
  text: string;
  /** When it was sent, in words. */
  time: string;
};

/** A conversation, oldest message first, as a phone shows it: the own side on the right, the newest in view. */
export function MessageThread({ messages }: { messages: readonly ThreadMessage[] }) {
  return (
    <ol data-slot="message-thread" className="flex flex-col gap-3">
      {messages.map(({ id, own, from, text, time }, at) => (
        <li
          key={id}
          ref={at === messages.length - 1 ? scrollHere : undefined}
          className={cn(
            "flex max-w-11/12 flex-col gap-1",
            own ? "items-end self-end" : "items-start self-start",
          )}
        >
          <span className="sr-only">{from}</span>
          <p
            className={cn(
              "rounded-xl border px-3.5 py-2.5 wrap-anywhere whitespace-pre-line",
              own ? "border-transparent bg-primary-soft" : "border-border-strong bg-muted",
            )}
          >
            {text}
          </p>
          <span className="text-xs text-muted-foreground tabular">{time}</span>
        </li>
      ))}
    </ol>
  );
}
