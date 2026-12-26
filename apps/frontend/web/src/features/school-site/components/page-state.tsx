import type { SitePage } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

/** Where a page stands, for whoever works on it. */
export function PageState({ page }: { page?: SitePage }) {
  if (!page) return <span className="text-muted-foreground">{m.web_page_blank()}</span>;
  if (!page.live) return <Badge>{m.web_page_draft()}</Badge>;
  if (page.changed) return <Badge tone="info">{m.web_page_changed()}</Badge>;
  return <Badge tone="success">{m.web_page_live()}</Badge>;
}
