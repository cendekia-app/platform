import { m } from "@cendekia/i18n/messages";
import type { ComponentProps } from "react";

import { badgeCount } from "../model/badge-count";

/** The prototype's bell: a body at partial opacity over a solid clapper, on an 18 px grid. */
function BellGlyph() {
  return (
    <svg viewBox="0 0 18 18" fill="currentColor" aria-hidden className="size-4.5">
      <path
        fillRule="evenodd"
        clipRule="evenodd"
        fillOpacity={0.55}
        d="M3.5 6.5C3.5 3.46279 5.96279 1 9 1C12.0372 1 14.5 3.46279 14.5 6.5V10.75C14.5 11.4408 15.0592 12 15.75 12C16.1642 12 16.5 12.3358 16.5 12.75C16.5 13.1642 16.1642 13.5 15.75 13.5H2.25C1.83579 13.5 1.5 13.1642 1.5 12.75C1.5 12.3358 1.83579 12 2.25 12C2.94079 12 3.5 11.4408 3.5 10.75V6.5Z"
      />
      <path d="M10.2 15H7.80099C7.64999 15 7.50799 15.068 7.41299 15.185C7.31799 15.302 7.28099 15.456 7.31199 15.603C7.48499 16.425 8.17999 17 9.00099 17C9.82199 17 10.517 16.425 10.69 15.603C10.721 15.456 10.684 15.302 10.589 15.185C10.494 15.068 10.351 15 10.2 15Z" />
    </svg>
  );
}

/**
 * The header's bell button: the unread count in a red badge on its corner, and the count in its name. It takes the
 * props a popover trigger hands it.
 */
export function NotificationBell({
  unread,
  ...props
}: ComponentProps<"button"> & { unread: number }) {
  return (
    <button
      type="button"
      aria-label={
        unread > 0 ? m.shell_notifications_unread({ count: unread }) : m.shell_notifications()
      }
      className="relative grid size-8 place-items-center rounded-sm text-muted-foreground transition-transform outline-none hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring active:scale-90 motion-reduce:active:scale-100 pointer-coarse:after:absolute pointer-coarse:after:-inset-1.5"
      {...props}
    >
      <BellGlyph />
      {unread > 0 && (
        <span
          aria-hidden
          className="pointer-events-none absolute top-0 right-0 z-10 grid h-3 min-w-3 place-items-center rounded-full bg-destructive px-0.75 text-[6.72px] leading-none font-semibold tracking-tight text-white tabular-nums"
        >
          {badgeCount(unread)}
        </span>
      )}
    </button>
  );
}
