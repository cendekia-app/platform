import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { NewspaperIcon } from "@phosphor-icons/react";

import { siteApi } from "../hooks/site-api";
import type { TabProps } from "./site-page";

/** The announcements for the whole school; the principal picks which of them are news (0072 FR-004). */
export const NewsTab = ({ unit, site: { news }, can, ask, hide }: TabProps) => (
  <Card>
    <CardHeader icon={<NewspaperIcon />} title={m.web_tab_news()} />
    {news.length === 0 ? (
      <EmptyState title={m.web_news_none()} description={m.web_news_none_hint()} />
    ) : (
      <ul className="divide-y px-5 pb-2">
        {news.map(({ id, title, publishedAt, on }) => (
          <li key={id} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3 text-sm">
            <span className="flex min-w-48 flex-1 flex-col">
              <span className="font-medium">{title}</span>
              <span className="text-muted-foreground">{formatDate(new Date(publishedAt))}</span>
            </span>
            {on && <Badge tone="success">{m.web_news_on()}</Badge>}
            {!on && !can.publish && <Badge>{m.web_news_off()}</Badge>}
            {can.publish && (
              <Button
                className="pointer-coarse:min-h-11"
                aria-label={`${on ? m.web_hide() : m.web_show()} ${title}`}
                onClick={() =>
                  on
                    ? hide({
                        done: m.web_hidden({ name: title }),
                        send: () => siteApi.setNews(unit, id, false),
                      })
                    : ask({
                        title: m.web_show_ask({ name: title }),
                        about: m.web_show_about(),
                        action: m.web_show(),
                        done: m.web_shown({ name: title }),
                        send: () => siteApi.setNews(unit, id, true),
                      })
                }
              >
                {on ? m.web_hide() : m.web_show()}
              </Button>
            )}
          </li>
        ))}
      </ul>
    )}
  </Card>
);
