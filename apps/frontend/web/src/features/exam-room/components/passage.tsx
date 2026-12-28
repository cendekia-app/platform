import type { ExamMedia } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { HighlighterIcon } from "@phosphor-icons/react";
import { type CSSProperties, useState } from "react";

import { Picture } from "~/components/questions/files";
import { Line, Words } from "~/components/questions/words";

import { sentences } from "../model/answer";
import type { TextSize } from "./room-bar";

/** The reading beside its question, with a marker for the sentences that matter. */
export function Passage({
  text,
  picture,
  size,
  marked,
  onMark,
}: {
  text: string;
  picture?: ExamMedia;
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
      className="min-w-0 overflow-y-auto border-b bg-card px-4 pb-4 outline-none focus-visible:shadow-focus max-md:max-h-64 md:border-r md:border-b-0 md:px-6 md:pb-8 lg:px-8"
    >
      <div className="sticky top-0 z-1 flex min-h-16 items-center justify-between gap-3 bg-card py-3">
        <h2 className="text-lg font-semibold">{m.exr_reading()}</h2>
        {text && (
          <Button
            variant="ghost"
            className="-mr-2 min-h-11"
            aria-pressed={marking}
            onClick={() => setMarking(!marking)}
          >
            <HighlighterIcon aria-hidden weight={marking ? "fill" : "regular"} />
            {m.exr_marker()}
          </Button>
        )}
      </div>
      {marking && <p className="mb-2 text-sm text-muted-foreground">{m.exr_marker_how()}</p>}
      <div style={{ "--zoom": size } as CSSProperties} className="flex zoom-text flex-col gap-4">
        {text && (
          <Words
            text={text}
            className="max-w-prose text-base leading-relaxed text-prose"
            line={(line, from) =>
              sentences(line).map(({ at, text: sentence }) => (
                <Sentence
                  key={at}
                  text={sentence}
                  marked={marked.includes(from + at)}
                  onMark={marking ? () => onMark(from + at) : undefined}
                />
              ))
            }
          />
        )}
        {picture && <Picture zoom media={picture} className="max-h-none" />}
      </div>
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
  const Mark = marked ? "mark" : "span";
  return (
    <Mark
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
      <Line text={text} />
    </Mark>
  );
}
