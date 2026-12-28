import { Avatar } from "@cendekia/ui/components/avatar";
import { CaretRightIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

/** Keep the family and class together at every width. The private text belongs inside the sheet. */
export function FamilyInboxRow({
  name,
  detail,
  children,
  when,
  onOpen,
}: {
  name: string;
  detail: string;
  children: ReactNode;
  when: string;
  onOpen: () => void;
}) {
  return (
    <li>
      <button
        type="button"
        className="flex w-full items-center gap-3 rounded-lg px-3 py-3 text-start text-sm outline-none hover:bg-subtle focus-visible:shadow-focus active:bg-muted"
        onClick={onOpen}
      >
        <Avatar name={name} size="md" aria-hidden />
        <span className="flex min-w-0 flex-1 flex-col gap-1 wrap-anywhere">
          <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <span className="font-semibold">{name}</span>
            {children}
          </span>
          <span className="text-muted-foreground">{detail}</span>
          <span className="text-xs text-muted-foreground tabular @lg:hidden">{when}</span>
        </span>
        <span className="hidden text-muted-foreground tabular @lg:block">{when}</span>
        <CaretRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
      </button>
    </li>
  );
}
