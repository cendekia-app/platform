import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";

import { useCurrentRoute } from "../hooks/use-current-route";
import { pageLabel } from "../model/page-label";
import { titleCase } from "../model/title-case";

/**
 * A page the menu lists that is not built yet: the shell around it, the page's name and a line that says it is on its
 * way, so every menu entry of the prototype opens somewhere until its own page lands.
 */
export function UpcomingPage() {
  const label = pageLabel(useCurrentRoute());
  const title = label ? titleCase(label()) : "";
  return (
    <section aria-labelledby="upcoming-title" className="flex flex-col gap-6">
      <h1 id="upcoming-title" className="text-xl font-semibold">
        {title}
      </h1>
      <EmptyState title={title} description={m.shell_upcoming()} />
    </section>
  );
}
