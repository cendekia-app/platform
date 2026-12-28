import type { TimeZone } from "@cendekia/i18n";
import { useQuery } from "@tanstack/react-query";

import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

/** The clock of the school; Western Indonesia Time until that is known. */
export const useUnitZone = (unit: string): TimeZone =>
  asTimeZone(useQuery(unitZoneQuery(unit)).data);
