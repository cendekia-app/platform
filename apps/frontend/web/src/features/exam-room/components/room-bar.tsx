import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Segmented } from "@cendekia/ui/components/segmented";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon, CloudSlashIcon, TextAaIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Check } from "~/components/forms/check";

import type { ExamAnswers } from "../hooks/use-exam-answers";
import { clockText } from "../model/clock";

/** From here on the clock stands out, and a hidden clock comes back. */
const lastMinutes = 5 * 60;

export type TextSize = "1" | "1.15" | "1.3";

/** The title, the clock and whether the answers are safe. It never scrolls away. */
export function RoomBar({
  title,
  left,
  work,
  size,
  onSize,
}: {
  title: string;
  left: number;
  work: ExamAnswers;
  size: TextSize;
  onSize: (size: TextSize) => void;
}) {
  const [timed, setTimed] = useState(true);
  return (
    <header className="sticky top-0 z-20 grid grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-x-2 border-b bg-card px-4 py-2 md:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] lg:px-6">
      <h1 className="truncate font-semibold md:self-end">{title}</h1>
      <Clock left={left} timed={timed} />
      <Popover>
        <PopoverTrigger asChild>
          <Button
            variant="ghost"
            className="min-h-11 justify-self-end md:row-span-2"
            aria-label={m.exr_look()}
          >
            <TextAaIcon aria-hidden className="size-5" />
          </Button>
        </PopoverTrigger>
        <PopoverContent className="flex w-72 flex-col gap-3">
          <p className="text-sm font-medium">{m.exr_text_size()}</p>
          <Segmented<TextSize>
            fill
            label={m.exr_text_size()}
            value={size}
            onChange={onSize}
            options={[
              { value: "1", label: m.exr_text_normal() },
              { value: "1.15", label: m.exr_text_large() },
              { value: "1.3", label: m.exr_text_larger() },
            ]}
          />
          <Check label={m.exr_clock_show()} checked={timed} onChange={setTimed} />
          <p className="text-xs text-muted-foreground">{m.exr_clock_back()}</p>
        </PopoverContent>
      </Popover>
      <Saved work={work} />
    </header>
  );
}

function Clock({ left, timed }: { left: number; timed: boolean }) {
  const late = left <= lastMinutes;
  return (
    <div className="md:row-span-2">
      <p
        role="timer"
        aria-label={m.exr_time_left()}
        className={cn(
          "rounded-md px-2 py-0.5 text-xl font-semibold tabular md:text-2xl",
          late && "bg-destructive-soft text-destructive-ink",
          !late && !timed && "sr-only",
        )}
      >
        {clockText(left)}
      </p>
      <output className="sr-only">{late && left > 0 ? m.exr_last_minutes() : ""}</output>
    </div>
  );
}

/** Always says whether the answers are safe, and never in the tone of an alarm. */
function Saved({ work: { waits, stuck, refused } }: { work: ExamAnswers }) {
  const Icon = stuck ? CloudSlashIcon : CheckCircleIcon;
  const text = stuck
    ? m.exr_offline({ count: formatNumber(waits) })
    : refused
      ? m.exr_refused({ count: formatNumber(refused) })
      : waits
        ? m.exr_saving()
        : m.exr_saved();
  return (
    <output className="flex items-start gap-1.5 text-xs text-muted-foreground max-md:col-span-full md:col-start-1 md:row-start-2">
      <Icon
        aria-hidden
        className={cn("size-4 shrink-0", stuck ? "text-warning" : "text-success")}
      />
      {text}
    </output>
  );
}
