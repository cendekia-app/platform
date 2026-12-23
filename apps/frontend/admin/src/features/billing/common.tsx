import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";

export function field(data: FormData, name: string) {
  const v = data.get(name);
  return typeof v === "string" ? v.trim() : "";
}
/** A whole number typed with or without thousand dots; NaN for anything else. */
export function integer(data: FormData, name: string) {
  const typed = field(data, name);
  const raw = /^-?\d{1,3}(\.\d{3})+$/.test(typed) ? typed.replaceAll(".", "") : typed;
  if (!/^-?\d{1,16}$/.test(raw)) return Number.NaN;
  const value = Number(BigInt(raw));
  return Number.isSafeInteger(value) ? value : Number.NaN;
}
export function useDecision() {
  const client = useQueryClient();
  return {
    refresh: () => client.invalidateQueries({ queryKey: ["billing"] }),
    refusal: (error: unknown) => {
      if (
        error instanceof ApiError &&
        error.status >= 400 &&
        error.status < 500 &&
        error.status !== 408
      ) {
        return error.status === 412 ? m.prepaid_refused() : error.title || m.prepaid_refused();
      }
      return undefined;
    },
  };
}

/** Holds a form that is checked once more before it is sent. Stays open after saving, so the answer is read there. */
export function DecisionSheet({
  title,
  description,
  onClose,
  children,
}: {
  title: string;
  description?: string;
  onClose: () => void;
  children: ReactNode;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent {...(description ? {} : { "aria-describedby": undefined })}>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          {description && <SheetDescription>{description}</SheetDescription>}
        </SheetHeader>
        <SheetBody>{children}</SheetBody>
      </SheetContent>
    </Sheet>
  );
}
