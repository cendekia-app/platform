import type { FamilyAnnouncement } from "@cendekia/api-client/communication";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { MegaphoneIcon } from "@phosphor-icons/react";
import { useInfiniteQuery } from "@tanstack/react-query";

import { childAnnouncementsQuery } from "../hooks/child-api";
import { MoreButton } from "./more-button";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const aboutOf = ({ publishedAt, classGroupName }: FamilyAnnouncement) => {
  const date = formatDate(new Date(publishedAt));
  return classGroupName ? m.child_news_class({ date, name: classGroupName }) : date;
};

export function ChildAnnouncements({ child }: { child: string }) {
  const query = useInfiniteQuery(childAnnouncementsQuery(child));
  return (
    <PartCard title={m.nav_announcements()} icon={<MegaphoneIcon />} query={query}>
      {({ items }) => (
        <>
          {items.length === 0 ? (
            <PartNote>{m.ann_empty()}</PartNote>
          ) : (
            <ul className="divide-y divide-border">
              {items.map((item) => (
                <ReaderRow key={item.id} title={item.title} about={aboutOf(item)}>
                  <p className="wrap-anywhere whitespace-pre-line">{item.body}</p>
                </ReaderRow>
              ))}
            </ul>
          )}
          <MoreButton query={query} />
        </>
      )}
    </PartCard>
  );
}
