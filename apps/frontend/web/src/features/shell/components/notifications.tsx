import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { useState } from "react";

import { useShell } from "../hooks/use-shell";
import { noticeTime } from "../model/notice-time";
import type { NoticeKind } from "../model/shell-repository";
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

/** The bell in the header: the unread count on its badge, and the scope's notices in a popover. */
export function Notifications() {
  const { notices, markNoticesRead } = useShell();
  const items = notices.slice(0, shown);
  const unread = items.filter((n) => n.unread).length;
  // The moment the bell first drew; times older than today read as dates.
  const [now] = useState(() => new Date());
  return (
    <Popover>
      <PopoverTrigger asChild>
        <NotificationBell unread={unread} />
      </PopoverTrigger>
      <PopoverContent className="w-88 p-0">
        <div className="flex items-center justify-between border-b px-4 py-3">
          <h2 className="text-sm font-medium">{m.shell_notifications()}</h2>
          {unread > 0 && (
            <Button variant="ghost" size="xs" onClick={() => markNoticesRead()}>
              {m.shell_mark_read()}
            </Button>
          )}
        </div>
        {items.length === 0 ? (
          <p className="px-4 py-8 text-center text-sm text-muted-foreground">
            {m.shell_no_notifications()}
          </p>
        ) : (
          <ul className="max-h-96 overflow-y-auto p-1.5">
            {items.map((n) => {
              const NoticeGlyph = glyph[n.kind];
              return (
                <li key={n.id} className="flex w-full gap-3 rounded-lg p-2.5">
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
                    <span className="mt-0.5 block text-xs leading-4 text-muted-foreground">
                      {n.body}
                    </span>
                  </span>
                </li>
              );
            })}
          </ul>
        )}
      </PopoverContent>
    </Popover>
  );
}
