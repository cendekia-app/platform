import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";

import { roleHierarchy } from "../model/roles";

/** The roles in one plain list, highest first, each with what it can do and where (spec 0005 UX-001, UX-002). */
export function RoleHierarchy() {
  return (
    <Card>
      <CardHeader title={m.access_hierarchy_title()} description={m.access_hierarchy_note()} />
      <ol className="flex flex-col gap-1 px-5 pb-5">
        {roleHierarchy.map((role, index) => (
          <li key={role.key} className="flex gap-3 rounded-lg px-2 py-2.5">
            <span
              aria-hidden
              className="grid size-6 shrink-0 place-items-center rounded-full bg-subtle text-xs font-medium text-muted-foreground tabular"
            >
              {index + 1}
            </span>
            <div className="flex min-w-0 flex-col gap-0.5">
              <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                {role.name()}
                {role.readOnly && <Badge>{m.access_read_only()}</Badge>}
              </p>
              <p className="text-sm text-muted-foreground">{role.summary()}</p>
              <p className="text-xs text-muted-foreground">{role.scope()}</p>
            </div>
          </li>
        ))}
      </ol>
    </Card>
  );
}
