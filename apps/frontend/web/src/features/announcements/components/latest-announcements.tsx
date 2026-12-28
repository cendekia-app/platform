import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { MegaphoneIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { announcementsApi, keys } from "../hooks/announcements-api";
import { audienceName } from "../model/announcement";

const SHOWN = 3;

/** The newest announcements this person may read, for the home page. Shows nothing when there are none. */
export function LatestAnnouncements({ unit }: { unit: string }) {
  const zone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const { data, isError } = useQuery({
    queryKey: [...keys.all(unit), "latest"],
    queryFn: () => announcementsApi.list(unit, "published"),
  });
  if (isError)
    return (
      <Card className="p-4">
        <p role="alert" className="text-sm">
          {m.ann_latest_failed()}
        </p>
      </Card>
    );
  if (!data?.items.length) return null;
  return (
    <Card>
      <CardHeader icon={<MegaphoneIcon />} title={m.nav_announcements()} />
      <ul className="divide-y">
        {data.items.slice(0, SHOWN).map((row) => (
          <li key={row.id}>
            <Link
              to="/messaging/announcements"
              search={{ unit, id: row.id }}
              className="flex min-h-14 flex-col justify-center gap-0.5 px-5 py-2.5 text-sm wrap-anywhere outline-none hover:bg-muted focus-visible:shadow-focus"
            >
              <span className="line-clamp-2 font-medium">{row.title}</span>
              <span className="text-muted-foreground">
                {`${audienceName(row)} · ${formatDate(new Date(row.publishedAt ?? row.createdAt), { timeZone: zone })}`}
              </span>
            </Link>
          </li>
        ))}
      </ul>
      <div className="border-t px-5 py-3">
        <Button asChild className="pointer-coarse:min-h-11">
          <Link to="/messaging/announcements" search={{ unit }}>
            {m.ann_latest_all()}
          </Link>
        </Button>
      </div>
    </Card>
  );
}
