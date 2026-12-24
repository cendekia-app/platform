import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";

import { Facts } from "~/components/display/fact-list";

import { markText } from "../model/marks";
import { DecisionField, MarkField } from "./mark-fields";
import { DecisionBadge, recordLacks, type MarksProps } from "./marks-table";

/** One pupil's decision and marks on a phone. What is typed stays on the page until it is saved there. */
export function GraduateSheet({
  index,
  onGo,
  onClose,
  ...props
}: MarksProps & { index: number; onGo: (index: number) => void; onClose: () => void }) {
  const { subjects, pupils, entry, editable, onComplete } = props;
  const one = pupils[index];
  if (!one) return null;
  const lacks = recordLacks(one);
  const last = index === pupils.length - 1;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{one.pupil.name}</SheetTitle>
          <SheetDescription>
            {m.rep_entry_about({
              position: formatNumber(index + 1),
              all: formatNumber(pupils.length),
            })}
          </SheetDescription>
        </SheetHeader>
        <SheetBody key={one.pupil.id}>
          {lacks && (
            <Notice
              tone="warning"
              className="mb-4"
              title={lacks}
              action={
                onComplete && (
                  <Button onClick={() => onComplete(one)}>{m.ofc_complete_record()}</Button>
                )
              }
            />
          )}
          {editable ? (
            <div className="flex flex-col divide-y text-sm">
              <div className="flex items-center justify-between gap-4 py-2">
                <span>{m.ofc_decision()}</span>
                <span className="w-40 shrink-0">
                  <DecisionField one={one} entry={entry} />
                </span>
              </div>
              {subjects.map((subject, column) => (
                <div key={subject} className="flex items-center justify-between gap-4 py-2">
                  <span aria-hidden>{subject}</span>
                  <MarkField {...{ one, column, subject, entry }} className="w-24 shrink-0" />
                </div>
              ))}
            </div>
          ) : (
            <Facts
              items={[
                { label: m.ofc_decision(), value: <DecisionBadge graduated={one.graduated} /> },
                ...subjects.map((label, column) => ({
                  label,
                  value: markText(one, column) || "–",
                })),
              ]}
            />
          )}
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={onClose}>
            {m.ofc_done()}
          </Button>
          {!last && (
            <Button className="sm:ml-auto" variant="primary" onClick={() => onGo(index + 1)}>
              {m.ofc_next_pupil()}
              <CaretRightIcon aria-hidden />
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
