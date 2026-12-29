import { m } from "@cendekia/i18n/messages";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";

import { portalHome } from "~/lib/portal-paths";
export function DemoEntry() {
  return (
    <EntryFrame title={m.entry_demo()}>
      {(
        [
          ["superadmin", m.role_superadmin()],
          ["guardian", m.role_guardian()],
          ["student", m.entry_student()],
        ] as const
      ).map(([role, label]) => (
        <a
          key={role}
          className="rounded-lg border border-border p-3 hover:bg-muted"
          href={(role === "superadmin" ? "/" : portalHome) + "?persona=" + role}
        >
          {label}
        </a>
      ))}
    </EntryFrame>
  );
}
