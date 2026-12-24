import { m } from "@cendekia/i18n/messages";
import { FirstAidKitIcon } from "@phosphor-icons/react";

import { NamedStaffPage } from "~/components/directory/named-staff-page";
import { PickUnit } from "~/components/states/pick-unit";

import { boardingApi, keys } from "../hooks/boarding-api";

/** Where the principal names who may open health records, without opening one (0063 BR-005). */
export function KeepersPage({ unit, canWrite }: { unit: string | null; canWrite: boolean }) {
  if (!unit) return <PickUnit title={m.nav_health_keepers()} />;
  return (
    <NamedStaffPage
      key={unit}
      icon={<FirstAidKitIcon />}
      canWrite={canWrite}
      queryKey={keys.keepers(unit)}
      read={() => boardingApi.keepers(unit)}
      write={(staff) => boardingApi.setKeepers(unit, staff)}
      staffOf={() => boardingApi.staff(unit)}
      words={{
        page: m.nav_health_keepers(),
        card: m.nav_health_post(),
        about: m.hpk_about(),
        add: m.hpk_add(),
        none: m.hpk_none(),
        noneHint: m.hpk_none_hint(),
        added: (name) => m.hpk_added({ name }),
        remove: m.hpk_remove(),
        removeAsk: (name) => m.hpk_remove_ask({ name }),
        removeAbout: (name) => m.hpk_remove_about({ name }),
        removed: (name) => m.hpk_removed({ name }),
      }}
    />
  );
}
