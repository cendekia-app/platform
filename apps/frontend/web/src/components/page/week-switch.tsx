import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { CaretLeftIcon, CaretRightIcon } from "@phosphor-icons/react";

import { addDays, weekName } from "~/lib/week";

/** The week a page shows, named by its days, with the way to the one before and after. */
export function WeekSwitch({
  monday,
  last,
  onGo,
}: {
  monday: string;
  /** The last week that opens; without it there is no end. */
  last?: string;
  onGo: (monday: string) => void;
}) {
  return (
    <div className="flex items-center gap-1.5">
      <Button size="icon" aria-label={m.jrn_previous()} onClick={() => onGo(addDays(monday, -7))}>
        <CaretLeftIcon />
      </Button>
      <output className="min-w-36 flex-1 text-center text-sm font-medium tabular">
        {weekName(monday, addDays(monday, 6))}
      </output>
      <Button
        size="icon"
        aria-label={m.jrn_next()}
        disabled={last !== undefined && monday >= last}
        onClick={() => onGo(addDays(monday, 7))}
      >
        <CaretRightIcon />
      </Button>
    </div>
  );
}
