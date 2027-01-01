import { m } from "@cendekia/i18n/messages";
import {
  CalendarCheckIcon,
  ChatsCircleIcon,
  ExamIcon,
  ReceiptIcon,
  WalletIcon,
} from "@phosphor-icons/react";
import type { ReactNode } from "react";

const destination =
  "min-h-14 min-w-0 flex-1 flex-col items-center justify-center gap-1 rounded-lg text-center text-sm font-medium wrap-anywhere text-foreground outline-none hover:bg-subtle focus-visible:shadow-focus active:bg-muted md:min-h-11 md:flex-row md:justify-start md:gap-3 md:px-3";

/** The school may not offer bills. Keep its shortcut out until the injected card holds confirmed bills. */
export function ChildIndex({ name, bills }: { name: string; bills: boolean }) {
  return (
    <nav
      aria-label={name}
      className="sticky bottom-0 z-10 order-last -mx-4 flex border-t bg-card px-1 pt-1 pb-safe md:static md:mx-0 md:flex-col md:border-none md:bg-transparent md:p-0"
    >
      <a href="#child-savings" className={`flex ${destination}`}>
        <WalletIcon aria-hidden className="size-5" />
        {m.portal_balance()}
      </a>
      {bills && (
        <a
          href="#child-bills"
          className={`hidden group-has-[#child-bills_[data-bills]]/child:flex ${destination}`}
        >
          <ReceiptIcon aria-hidden className="size-5" />
          {m.portal_bills()}
        </a>
      )}
      <a href="#child-attendance" className={`flex ${destination}`}>
        <CalendarCheckIcon aria-hidden className="size-5" />
        {m.nav_attendance()}
      </a>
      <a href="#child-reports" className={`flex ${destination}`}>
        <ExamIcon aria-hidden className="size-5" />
        {m.nav_report_cards()}
      </a>
      <a href="#child-messages" className={`flex ${destination}`}>
        <ChatsCircleIcon
          aria-hidden
          className="size-5 group-has-[#child-messages_[data-unread]]/child:hidden"
        />
        <span className="hidden rounded-md bg-subtle px-1.5 font-semibold text-primary group-has-[#child-messages_[data-unread]]/child:inline-flex md:order-last md:ml-auto">
          {m.portal_new()}
        </span>
        {m.nav_messages()}
      </a>
    </nav>
  );
}

export function Destination({ id, children }: { id: string; children: ReactNode }) {
  return (
    <div
      id={id}
      tabIndex={-1}
      className="scroll-mt-44 rounded-xl outline-none empty:hidden focus-visible:shadow-focus md:scroll-mt-20"
    >
      {children}
    </div>
  );
}
