import type { ClassGroup, Enrolment, Semester } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { api } from "../hooks/enrolments-api";
import { problem } from "../model/problem";
import { control } from "./search";

type Props = {
  unit: string;
  term: Semester;
  groups: ClassGroup[];
  row: Enrolment;
  close: (saved: boolean) => void;
};

/** Moves a student to another class group from a date. The earlier placement stays in the class history. */
export function MoveStudent({ unit, term, groups, row, close }: Props) {
  const save = useMutation({
    gcTime: 0,
    mutationFn: (body: Parameters<typeof api.move>[2]) => api.move(unit, row, body),
    onSuccess: () => close(true),
  });
  const [today] = useState(() => formatIsoDate(new Date()));
  const inTerm = today >= term.startsOn && today <= term.endsOn;
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close(false);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.enrol_move()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <p className="mb-4 wrap-anywhere">
            <strong>{row.studentName}</strong>
          </p>
          <form
            id="move-student"
            onChange={() => save.reset()}
            onSubmit={(e) => {
              e.preventDefault();
              const form = new FormData(e.currentTarget);
              if (!save.isPending)
                save.mutate({
                  classGroupId: form.get("group") as string,
                  effectiveFrom: form.get("date") as string,
                });
            }}
          >
            <fieldset disabled={save.isPending} className="grid min-w-0 gap-3">
              <label>
                {m.enrol_move_to()}
                <select className={control} name="group" required defaultValue="">
                  <option value="">—</option>
                  {groups
                    .filter((g) => g.id !== row.classGroupId)
                    .map((g) => (
                      <option key={g.id} value={g.id}>
                        {g.name}
                      </option>
                    ))}
                </select>
              </label>
              <label>
                {m.enrol_date()}
                <Input
                  type="date"
                  name="date"
                  required
                  min={term.startsOn}
                  max={term.endsOn}
                  defaultValue={inTerm ? today : term.startsOn}
                />
              </label>
            </fieldset>
          </form>
          {save.error && <p role="alert">{problem(save.error)}</p>}
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={save.isPending} onClick={() => close(false)}>
            {m.period_cancel()}
          </Button>
          <Button variant="primary" type="submit" form="move-student" disabled={save.isPending}>
            {m.enrol_move()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
