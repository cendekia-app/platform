import { m } from "@cendekia/i18n/messages";

import { useActiveUnit } from "~/hooks";

import { CashClosingState } from "./cash-closing-state";
import { LiveClosing } from "./live-closing";

export interface CashClosingPageProps {
  canCount?: boolean;
  canLock?: boolean;
  readHandovers?: boolean;
}

export function CashClosingPage({
  canCount = false,
  canLock = false,
  readHandovers = false,
}: CashClosingPageProps = {}) {
  const [unit] = useActiveUnit();
  if (unit)
    return (
      <LiveClosing
        readHandovers={readHandovers}
        key={unit}
        unit={unit}
        canCount={canCount}
        canLock={canLock}
      />
    );
  return <CashClosingState title={m.nav_day_close()} />;
}
