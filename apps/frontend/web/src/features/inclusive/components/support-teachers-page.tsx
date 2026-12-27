import { m } from "@cendekia/i18n/messages";
import { HandHeartIcon } from "@phosphor-icons/react";

import { NamedStaffPage } from "~/components/directory/named-staff-page";
import { PickUnit } from "~/components/states/pick-unit";

import { inclusiveApi, keys } from "../hooks/inclusive-api";

/** Where the principal names who writes learning plans, without reading one (0064 FR-001). */
export function SupportTeachersPage({
  unit,
  canWrite,
}: {
  unit: string | null;
  canWrite: boolean;
}) {
  if (!unit) return <PickUnit title={m.nav_support_teachers()} />;
  return (
    <NamedStaffPage
      key={unit}
      icon={<HandHeartIcon />}
      canWrite={canWrite}
      queryKey={keys.teachers(unit)}
      read={() => inclusiveApi.teachers(unit)}
      write={(staff) => inclusiveApi.setTeachers(unit, staff)}
      staffOf={() => inclusiveApi.staff(unit)}
      words={{
        page: m.nav_support_teachers(),
        card: m.nav_learning_plans(),
        about: m.inct_about(),
        add: m.inct_add(),
        none: m.inct_none(),
        noneHint: m.inct_none_hint(),
        added: (name) => m.inct_added({ name }),
        remove: m.hpk_remove(),
        removeAsk: (name) => m.hpk_remove_ask({ name }),
        removeAbout: (name) => m.inct_remove_about({ name }),
        removed: (name) => m.hpk_removed({ name }),
      }}
    />
  );
}
