import { getUnitProfile } from "@cendekia/api-client/org";
import type { TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export function asTimeZone(value: string | undefined): TimeZone {
  if (value === "Asia/Makassar" || value === "Asia/Jayapura") return value;
  return "Asia/Jakarta";
}

export function unitZoneQuery(unit: string) {
  return {
    queryKey: ["unit-time-zone", unit],
    staleTime: Infinity,
    retry: false,
    queryFn: async () => {
      const result = await getUnitProfile({ cache: "no-store", headers: { "X-Unit-ID": unit } });
      if (result.status !== 200) throw new Error("getUnitProfile");
      return result.data.timeZone;
    },
  };
}

/** "PIN terkunci sampai 10.45 WIB. …", in the unit's own time zone. */
export function pinLockedText(until: string, timeZone: string): string {
  const time = new Intl.DateTimeFormat("id-ID", {
    timeZone,
    hour: "2-digit",
    minute: "2-digit",
    timeZoneName: "short",
  }).format(new Date(until));
  return m.family_pin_locked_until({ time });
}
