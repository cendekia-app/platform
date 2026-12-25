import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { HighlighterIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { sentences } from "../model/answer";
import type { TextSize } from "./room-bar";

/** The reading beside its question, with a marker for the sentences that matter. */
export function Passage({
  text,
  size,
  marked,
  onMark,
}: {
  text: string;
  size: TextSize;
  marked: readonly number[];
  onMark: (sentence: number) => void;
}) {
  const [marking, setMarking] = useState(false);
  return (
    <section
      aria-label={m.exr_reading()}
      // Scrolls by itself, so a keyboard has to be able to reach it.
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex
      tabIndex={0}
      className="min-w-0 overflow-y-auto border-b bg-card px-4 pb-4 outline-none focus-visible:shadow-focus max-lg:max-h-[40dvh] lg:px-6 @3xl:border-r @3xl:border-b-0 @3xl:pb-6"
    >
      <div className="sticky top-0 z-1 flex min-h-14 items-center justify-between gap-3 bg-card py-2">
        <h2 className="text-sm font-semibold">{m.exr_reading()}</h2>
        <Button
          variant="ghost"
          className="min-h-11"
          aria-pressed={marking}
          onClick={() => setMarking(!marking)}
        >
          <HighlighterIcon aria-hidden weight={marking ? "fill" : "regular"} />
          {m.exr_marker()}
        </Button>
      </div>
      {marking && <p className="mb-2 text-sm text-muted-foreground">{m.exr_marker_how()}</p>}
      <p
        style={{ zoom: size }}
        className="max-w-prose text-base leading-relaxed wrap-anywhere whitespace-pre-line text-prose"
      >
        {sentences(text).map((sentence, i) => (
          <Sentence
            // Sentences never move, and two may read the same.
            // oxlint-disable-next-line react/no-array-index-key
            key={i}
            text={sentence}
            marked={marked.includes(i)}
            onMark={marking ? () => onMark(i) : undefined}
          />
        ))}
      </p>
    </section>
  );
}

function Sentence({
  text,
  marked,
  onMark,
}: {
  text: string;
  marked: boolean;
  onMark?: () => void;
}) {
  const Tag = marked ? "mark" : "span";
  return (
    <Tag
      className={cn(
        "rounded-xs text-inherit",
        marked && "bg-warning-soft text-warning-ink",
        onMark &&
          "cursor-pointer decoration-warning underline-offset-4 outline-none hover:underline focus-visible:shadow-focus",
      )}
      {...(onMark && {
        // A real button cannot break across lines like a sentence does.
        role: "button",
        tabIndex: 0,
        "aria-pressed": marked,
        onClick: onMark,
        onKeyDown: (event) => {
          if (event.key !== "Enter" && event.key !== " ") return;
          event.preventDefault();
          onMark();
        },
      })}
    >
      {text}
    </Tag>
  );
}
