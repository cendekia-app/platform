import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

/** A row that opens its full text in a sheet. */
export function ReaderRow({
  title,
  about,
  children,
}: {
  title: string;
  about: string;
  children: ReactNode;
}) {
  return (
    <li>
      <Sheet>
        <SheetTrigger className="flex min-h-11 w-full items-center justify-between gap-3 rounded-lg py-2.5 text-left outline-none hover:bg-subtle focus-visible:shadow-focus">
          <span className="min-w-0">
            <span className="block font-medium wrap-anywhere">{title}</span>
            <span className="block text-sm text-muted-foreground">{about}</span>
          </span>
          <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
        </SheetTrigger>
        <SheetContent width="lg">
          <SheetHeader>
            <SheetTitle className="wrap-anywhere">{title}</SheetTitle>
            <SheetDescription>{about}</SheetDescription>
          </SheetHeader>
          <SheetBody>{children}</SheetBody>
        </SheetContent>
      </Sheet>
    </li>
  );
}
