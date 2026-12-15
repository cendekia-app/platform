import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useState } from "react";

import { useShell } from "../hooks/use-shell";
import { noticeTime } from "../model/notice-time";
import type { Notice, NoticeKind } from "../model/shell-repository";
import {
  BanknotesOutline,
  CalendarDaysOutline,
  ChatBubbleLeftRightOutline,
  DocumentTextOutline,
  ExclamationTriangleOutline,
  type Glyph,
  UserPlusOutline,
} from "./heroicons";
import { NotificationBell } from "./notification-bell";

const glyph: Record<NoticeKind, Glyph> = {
  money: BanknotesOutline,
  alert: ExclamationTriangleOutline,
  academic: DocumentTextOutline,
  people: UserPlusOutline,
  calendar: CalendarDaysOutline,
  message: ChatBubbleLeftRightOutline,
};

/** The most notices the bell lists. */
const shown = 30;

/** One notice: its kind's glyph, the title with an unread dot, when it came and what it says. */
function NoticeItem({ notice: n, now }: { notice: Notice; now: Date }) {
  const NoticeGlyph = glyph[n.kind];
  return (
    <li className="flex w-full gap-3 rounded-lg p-2.5">
      <span className="grid size-8 shrink-0 place-items-center rounded-full bg-subtle text-muted-foreground shadow-[inset_0_0_0_1px_var(--border)]">
        <NoticeGlyph className="size-4" />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-2 text-sm font-medium">
          <span className="min-w-0 truncate">{n.title}</span>
          {n.unread && (
            <>
              <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-primary" />
              <span className="sr-only">{m.shell_unread()}</span>
            </>
          )}
          <time
            dateTime={n.at}
            className="ml-auto shrink-0 text-xs font-normal text-faint-foreground tabular-nums"
          >
            {noticeTime(n.at, now)}
          </time>
        </span>
        <span className="mt-0.5 block text-sm leading-5 text-muted-foreground">{n.body}</span>
      </span>
    </li>
  );
}

/**
 * The popover's body for the notices' state: shapes while they load, the failure with a retry, the empty inbox only
 * once they loaded with nothing in it, and otherwise the list.
 */
function NoticeBody({ items, now }: { items: readonly Notice[]; now: Date }) {
  const { noticesStatus, retryNotices } = useShell();
  if (noticesStatus === "pending")
    return (
      <SkeletonGroup label={m.shell_notifications_loading()} className="flex flex-col gap-1.5 p-4">
        <Skeleton className="h-10 w-full" />
        <Skeleton className="h-10 w-full" />
        <Skeleton className="h-10 w-full" />
      </SkeletonGroup>
    );
  if (noticesStatus === "error")
    return (
      <div role="alert" className="flex flex-col items-center gap-3 px-4 py-8 text-center">
        <p className="text-sm text-muted-foreground">{m.shell_notifications_failed()}</p>
        <Button variant="secondary" size="sm" onClick={retryNotices}>
          {m.shell_nav_retry()}
        </Button>
      </div>
    );
  return (
    <>
      {noticesStatus === "stale" && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-2">
          <output className="text-sm text-muted-foreground">{m.shell_notifications_stale()}</output>
          <Button variant="secondary" size="sm" onClick={retryNotices}>
            {m.shell_nav_retry()}
          </Button>
        </div>
      )}
      {items.length === 0 ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">
          {m.shell_no_notifications()}
        </p>
      ) : (
        <ul className="max-h-96 overflow-y-auto p-1.5">
          {items.map((n) => (
            <NoticeItem key={n.id} notice={n} now={now} />
          ))}
        </ul>
      )}
    </>
  );
}

/** The bell in the header: the unread count on its badge, and the scope's notices in a popover. */
export function Notifications() {
  const { notices, noticesStatus, markNoticesRead } = useShell();
  const items = notices.slice(0, shown);
  const unread = items.filter((n) => n.unread).length;
  // Taken each time the panel opens, so a tab left open past midnight reads yesterday's notices as dates.
  const [now, setNow] = useState(() => new Date());
  return (
    <Popover onOpenChange={(open) => open && setNow(new Date())}>
      <PopoverTrigger asChild>
        <NotificationBell unread={unread} />
      </PopoverTrigger>
      <PopoverContent className="w-88 p-0">
        <div className="flex items-center justify-between border-b px-4 py-3">
          <h2 className="text-sm font-medium">{m.shell_notifications()}</h2>
          {noticesStatus === "success" && unread > 0 && (
            <Button variant="ghost" size="xs" onClick={() => markNoticesRead()}>
              {m.shell_mark_read()}
            </Button>
          )}
        </div>
        <NoticeBody items={items} now={now} />
      </PopoverContent>
    </Popover>
  );
}
