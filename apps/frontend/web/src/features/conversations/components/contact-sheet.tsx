import { m } from "@cendekia/i18n/messages";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { type Found, PersonPicker } from "~/components/directory/person-picker";

import { conversationsApi, keys, type Talk } from "../hooks/conversations-api";

/** Chooses a child of the class, then one of the guardians who can read a message. */
export function ContactSheet({
  unit,
  onPick,
  onClose,
}: {
  unit: string;
  onPick: (talk: Talk) => void;
  onClose: () => void;
}) {
  const [child, setChild] = useState<Found>();
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.conv_write()}</SheetTitle>
          <SheetDescription>{m.conv_write_about()}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <PersonPicker
            source={["conversations", unit]}
            find={(term) => conversationsApi.children(unit, term)}
            label={m.conv_child()}
            placeholder={m.conv_find()}
            picked={child}
            onPick={setChild}
          />
          {child && <Guardians unit={unit} child={child} onPick={onPick} />}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Guardians({
  unit,
  child,
  onPick,
}: {
  unit: string;
  child: Found;
  onPick: (talk: Talk) => void;
}) {
  const query = useQuery({
    queryKey: keys.contacts(unit, child.id),
    queryFn: () => conversationsApi.contacts(unit, child.id),
    gcTime: 0,
  });
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-sm font-medium">{m.conv_guardian()}</h3>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.items.length === 0 ? (
            <p className="text-sm text-muted-foreground">{m.conv_no_guardian()}</p>
          ) : undefined
        }
      >
        {({ items }) => (
          <ul className="divide-y overflow-hidden rounded-lg border">
            {items.map(({ guardianId, name }) => (
              <li key={guardianId}>
                <button
                  type="button"
                  className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left text-sm font-medium outline-none focus-visible:shadow-focus active:bg-muted pointer-fine:hover:bg-subtle"
                  onClick={() =>
                    onPick({
                      studentId: child.id,
                      studentName: child.name,
                      guardianId,
                      guardianName: name,
                    })
                  }
                >
                  <span className="min-w-0 wrap-anywhere">{name}</span>
                  <CaretRightIcon aria-hidden className="shrink-0 text-muted-foreground" />
                </button>
              </li>
            ))}
          </ul>
        )}
      </ListState>
    </section>
  );
}
