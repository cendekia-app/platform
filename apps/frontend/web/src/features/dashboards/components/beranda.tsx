import { m } from "@cendekia/i18n/messages";
import { buttonVariants } from "@cendekia/ui/components/button";
import { CheckBadgeIcon } from "@heroicons/react/20/solid";

import { RouteLink } from "~/components/dashboard/route-link";
import type { PagePath } from "~/lib/page-path";

export function ApprovalsLink({ route }: { route: PagePath }) {
  return (
    <RouteLink route={route} className={buttonVariants({ variant: "primary" })}>
      <CheckBadgeIcon />
      {m.nav_approvals()}
    </RouteLink>
  );
}
