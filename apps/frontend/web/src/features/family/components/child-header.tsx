import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Facts, Tags } from "@cendekia/ui/components/tag";

import type { ChildProfile } from "../model/family-repository";

/** Child identity row shared by the guardian and student views. */
export function ChildHeader({ child, subtitle }: { child: ChildProfile; subtitle?: string }) {
  return (
    <div className="flex items-center gap-3">
      <Avatar name={child.name} size="xl" />
      <div className="min-w-0">
        <h1 className="truncate text-2xl font-semibold text-foreground">{child.name}</h1>
        {subtitle ? (
          <div className="truncate text-sm text-muted-foreground">
            <Facts>{subtitle}</Facts>
          </div>
        ) : (
          <Tags
            items={[
              m.portal_class_label({ code: child.classCode }),
              child.school,
              m.portal_teacher({ name: child.homeroom }),
            ]}
          />
        )}
      </div>
    </div>
  );
}
