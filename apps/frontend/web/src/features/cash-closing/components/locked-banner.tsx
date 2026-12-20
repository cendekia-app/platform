import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { useActiveUnit } from "~/hooks";
import { useBusinessDay } from "~/hooks/use-business-day";

export function LockedBanner() {
  const [unit] = useActiveUnit();
  const { data } = useBusinessDay(unit);
  return data?.todayLocked ? (
    <output className="block bg-subtle px-4 py-3 text-sm font-medium">
      {m.closing_locked_banner({ date: formatDate(new Date(data.postingDate)) })}
    </output>
  ) : null;
}
