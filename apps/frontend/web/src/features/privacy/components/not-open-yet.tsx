import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";

/** Shown while Cendekia has not opened this part for the school yet. */
export function NotOpenYet() {
  return (
    <Card>
      <EmptyState title={m.privacy_not_open()} description={m.privacy_not_open_next()} />
    </Card>
  );
}
