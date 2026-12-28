import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

/** How a row that opens something looks and takes a press. */
export const rowClass =
  "flex min-h-11 w-full items-center justify-between gap-3 rounded-lg py-2.5 text-left outline-none hover:bg-subtle focus-visible:shadow-focus";

/** What such a row says: its name, one line about it, and where it stands. */
export const RowText = ({
  title,
  about,
  badge,
}: {
  title: string;
  about: string;
  badge?: ReactNode;
}) => (
  <>
    <span className="min-w-0 flex-1">
      <span className="block font-medium wrap-anywhere">{title}</span>
      <span className="line-clamp-2 text-sm text-muted-foreground">{about}</span>
    </span>
    {badge}
    <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
  </>
);

/** A row that opens its full text in a sheet. */
export function ReaderRow({
  title,
  about,
  subtitle = about,
  isNew = false,
  badge = isNew && <Badge tone="info">{m.portal_new()}</Badge>,
  onOpen,
  foot,
  children,
}: {
  title: string;
  about: string;
  /** The line under the title in the sheet, when the row's line would repeat the text. */
  subtitle?: string;
  /** The guardian has not opened it yet. */
  isNew?: boolean;
  /** Where the thing stands, in place of the mark for a new one. */
  badge?: ReactNode;
  onOpen?: () => void;
  /** What stays in view under the text, such as an answer. */
  foot?: ReactNode;
  children: ReactNode;
}) {
  return (
    <li data-unread={isNew || undefined}>
      <Sheet onOpenChange={(open) => open && onOpen?.()}>
        <SheetTrigger asChild>
          <button type="button" className={rowClass}>
            <RowText {...{ title, about, badge }} />
          </button>
        </SheetTrigger>
        <SheetContent width="lg">
          <SheetHeader>
            <SheetTitle className="wrap-anywhere">{title}</SheetTitle>
            <SheetDescription>{subtitle}</SheetDescription>
          </SheetHeader>
          <SheetBody>{children}</SheetBody>
          {foot && <SheetFooter>{foot}</SheetFooter>}
        </SheetContent>
      </Sheet>
    </li>
  );
}
