import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { PickUnit } from "~/components/states/pick-unit";
import { ConversationsPage } from "~/features/conversations";
import { useScopeUnit } from "~/features/shell";

function InboxRoute() {
  const unit = useScopeUnit();
  return unit ? (
    <ConversationsPage key={unit} unit={unit} />
  ) : (
    <PickUnit title={m.nav_conversations()} />
  );
}
export const Route = createFileRoute("/messaging/inbox")({ component: InboxRoute });
