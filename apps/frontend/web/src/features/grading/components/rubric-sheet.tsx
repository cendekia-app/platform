import type { Rubric } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CopyIcon, PencilSimpleIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";

import { gradingApi } from "../hooks/grading-api";

/** The wording of one rubric. Its author changes and retires it; anybody who may write copies it. */
export function RubricSheet({
  unit,
  rubric,
  canWrite,
  onEdit,
  onCopy,
  onDone,
  onClose,
}: {
  unit: string;
  rubric: Rubric;
  canWrite: boolean;
  onEdit: () => void;
  onCopy: () => void;
  onDone: (text: string) => () => void;
  onClose: () => void;
}) {
  const [retiring, retire] = useState(false);
  const own = canWrite && rubric.mine;
  return (
    <>
      <Sheet open onOpenChange={(visible) => !visible && onClose()}>
        <SheetContent width="md" aria-describedby={undefined}>
          <SheetHeader>
            <SheetTitle className="wrap-anywhere">{rubric.title}</SheetTitle>
          </SheetHeader>
          <SheetBody className="flex flex-col gap-5">
            {rubric.criteria.map((criterion) => (
              <section key={criterion.name} className="flex flex-col gap-2">
                <h3 className="text-sm font-medium wrap-anywhere">{criterion.name}</h3>
                <ul className="flex flex-col divide-y border-y text-sm">
                  {criterion.levels.map((level) => (
                    <li key={level.name} className="py-2">
                      <span className="flex justify-between gap-3">
                        <span className="wrap-anywhere">{level.name}</span>
                        <span className="tabular">{formatNumber(level.points)}</span>
                      </span>
                      {level.description && (
                        <span className="block wrap-anywhere text-muted-foreground">
                          {level.description}
                        </span>
                      )}
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </SheetBody>
          {canWrite && (
            <SheetFooter>
              {own && (
                <Button variant="ghost" onClick={() => retire(true)}>
                  {rubric.retired ? m.rub_restore() : m.rub_retire()}
                </Button>
              )}
              <Button onClick={onCopy}>
                <CopyIcon aria-hidden />
                {m.rub_copy()}
              </Button>
              {own && !rubric.retired && (
                <Button variant="primary" onClick={onEdit}>
                  <PencilSimpleIcon aria-hidden />
                  {m.tt_edit()}
                </Button>
              )}
            </SheetFooter>
          )}
        </SheetContent>
      </Sheet>
      {retiring && (
        <AskDialog
          title={
            rubric.retired
              ? m.rub_restore_ask({ title: rubric.title })
              : m.rub_retire_ask({ title: rubric.title })
          }
          about={rubric.retired ? m.rub_restore_about() : m.rub_retire_about()}
          action={rubric.retired ? m.rub_restore() : m.rub_retire()}
          send={() =>
            gradingApi.saveRubric(unit, rubric, {
              title: rubric.title,
              criteria: rubric.criteria,
              retired: !rubric.retired,
            })
          }
          onDone={onDone(rubric.retired ? m.rub_restored() : m.rub_retired_done())}
          onClose={() => retire(false)}
        />
      )}
    </>
  );
}
