import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useId, useMemo, useState } from "react";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { useNoticeActions } from "../hooks/use-notice-actions";
import { shellQueryKey, useShell } from "../hooks/use-shell";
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
import { NoticeAction } from "./notice-action";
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
function NoticeItem({
  notice: n,
  now,
  onOpen,
}: {
  notice: Notice;
  now: Date;
  onOpen?: (item: Notice) => void;
}) {
  const NoticeGlyph = glyph[n.kind];
  return (
    <li>
      <button
        type="button"
        aria-label={m.notify_open() + " · " + n.title}
        aria-disabled={!onOpen}
        onClick={() => {
          onOpen?.(n);
        }}
        className="flex w-full gap-3 rounded-lg p-2.5 text-left hover:bg-subtle"
      >
        <span className="grid size-8 shrink-0 place-items-center rounded-full bg-subtle text-muted-foreground ring-1 ring-border ring-inset">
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
      </button>
    </li>
  );
}

/**
 * The popover's body for the notices' state: shapes while they load, the failure with a retry, the empty inbox only
 * once they loaded with nothing in it, and otherwise the list.
 */
function NoticeBody({
  items,
  now,
  page,
}: {
  items: readonly Notice[];
  now: Date;
  /** On its own page the list runs its full length and an empty inbox sits in the middle. */
  page?: boolean;
}) {
  const { noticesStatus, retryNotices } = useShell();
  const { read } = useNoticeActions();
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
      {read.isError && <p role="alert">{m.shell_notifications_failed()}</p>}
      {noticesStatus === "stale" && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-2">
          <output className="text-sm text-muted-foreground">{m.shell_notifications_stale()}</output>
          <Button variant="secondary" size="sm" onClick={retryNotices}>
            {m.shell_nav_retry()}
          </Button>
        </div>
      )}
      {items.length === 0 && page ? (
        <EmptyState title={m.shell_no_notifications()} />
      ) : items.length === 0 ? (
        <p className="px-4 py-8 text-center text-sm text-muted-foreground">
          {m.shell_no_notifications()}
        </p>
      ) : (
        <ul className={page ? "p-1.5" : "max-h-96 overflow-y-auto p-1.5"}>
          {items.map((n) => (
            <NoticeItem
              key={n.id}
              notice={n}
              now={now}
              onOpen={noticesStatus === "success" && !read.isPending ? read.mutate : undefined}
            />
          ))}
        </ul>
      )}
    </>
  );
}

/** The bell in the header: the unread count on its badge, and the scope's notices in a popover. */
export function Notifications() {
  const { hasInbox, notices, noticesStatus, markNoticesRead, unreadCount: unread } = useShell();
  const [unit] = useActiveUnit();
  const { writable } = useNoticeActions();
  const titleId = useId();
  const [expanded, setExpanded] = useState(false);
  const items = notices.slice(0, shown);

  // Taken each time the panel opens, so a tab left open past midnight reads yesterday's notices as dates.
  const [now, setNow] = useState(() => new Date());
  if (!hasInbox) return null;
  return (
    <Popover
      open={expanded}
      onOpenChange={(open) => {
        setExpanded(open);
        if (open) setNow(new Date());
      }}
    >
      <PopoverTrigger asChild>
        <NotificationBell unread={unread} />
      </PopoverTrigger>
      <PopoverContent aria-labelledby={titleId} className="w-88 p-0">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b px-4 py-3">
          <h2 id={titleId} className="text-sm font-medium">
            {m.shell_notifications()}
          </h2>
          {noticesStatus === "success" && unread > 0 && (!unit || writable) && (
            <NoticeAction
              key={unit}
              title={m.shell_mark_read()}
              prompt={m.notify_confirm_read()}
              onConfirm={markNoticesRead}
            />
          )}
        </div>
        <NoticeBody items={items} now={now} />
        {unit && (
          <Link
            className="block border-t p-3 text-center text-sm font-medium text-primary"
            to="/notifications"
            onClick={() => setExpanded(false)}
            search
          >
            {m.notify_all()}
          </Link>
        )}
      </PopoverContent>
    </Popover>
  );
}

export function InboxPage() {
  const [now] = useState(() => new Date());
  const [unit] = useActiveUnit();
  const { hasInbox, notices, unreadCount, markNoticesRead } = useShell();
  const { writable } = useNoticeActions();
  const next = notices.at(-1)?.nextCursor;
  const canMark = writable && unreadCount > 0;
  const markRead = useMemo(
    () =>
      canMark ? (
        <NoticeAction
          key={unit}
          title={m.shell_mark_read()}
          prompt={m.notify_confirm_read()}
          onConfirm={markNoticesRead}
        />
      ) : undefined,
    [canMark, unit, markNoticesRead],
  );
  if (!hasInbox) return <NotFoundScreen />;
  return (
    <Page>
      <PageHeader title={m.shell_notifications()} actions={markRead} />
      <Block>
        <Card>
          <NoticeBody page items={notices} now={now} />
          {unit && next && <OlderNotices key={unit + next} unit={unit} cursor={next} />}
        </Card>
      </Block>
    </Page>
  );
}

function OlderNotices({ unit, cursor }: { unit: string; cursor: string }) {
  const [now] = useState(() => new Date());
  const { shell } = useRepositories();
  const { noticesStatus } = useShell();
  const [open, setOpen] = useState(false);
  const page = useQuery({
    queryKey: [...shellQueryKey, "notices", unit, cursor],
    queryFn: () => shell.getNotices(unit, cursor),
    enabled: open && noticesStatus === "success",
  });
  const next = page.data?.at(-1)?.nextCursor;
  if (noticesStatus !== "success") return null;
  if (!open)
    return (
      <Button variant="secondary" onClick={() => setOpen(true)}>
        {m.notify_next()}
      </Button>
    );
  if (page.isError)
    return <Button onClick={() => void page.refetch()}>{m.shell_nav_retry()}</Button>;
  if (page.isPending) return <Skeleton className="h-24" />;
  return (
    <>
      <NoticeBody page items={page.data} now={now} />
      {next && <OlderNotices unit={unit} cursor={next} />}
    </>
  );
}
