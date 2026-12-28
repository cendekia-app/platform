import { formatMonthYear } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { CaretLeftIcon, CaretRightIcon } from "@phosphor-icons/react";

const move = (month: string, count: number) => {
  const next = new Date(`${month}-01T00:00:00Z`);
  next.setUTCMonth(next.getUTCMonth() + count);
  return next.toISOString().slice(0, 7);
};

/** The month a page shows, written "2026-07", with the way to the one before and after. */
export function MonthSwitch({
  month,
  first,
  last,
  onGo,
}: {
  month: string;
  first: string;
  last: string;
  onGo: (month: string) => void;
}) {
  return (
    <div className="flex flex-1 items-center gap-1.5">
      <Button
        size="icon"
        aria-label={m.month_previous()}
        disabled={month <= first}
        onClick={() => onGo(move(month, -1))}
      >
        <CaretLeftIcon />
      </Button>
      <output className="min-w-36 flex-1 text-center text-sm font-medium tabular">
        {formatMonthYear(new Date(`${month}-01T00:00:00Z`), { timeZone: "UTC" })}
      </output>
      <Button
        size="icon"
        aria-label={m.month_next()}
        disabled={month >= last}
        onClick={() => onGo(move(month, 1))}
      >
        <CaretRightIcon />
      </Button>
    </div>
  );
}
