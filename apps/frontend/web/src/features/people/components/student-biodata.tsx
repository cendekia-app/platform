import type { BiodataPart, Student } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { ClipboardTextIcon, LockSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { answered, labelOf } from "~/lib/biodata";

import { biodata, savePart, sensitivePart } from "../hooks/biodata-api";
import { type BiodataAccess, formAnswers, progress } from "../model/biodata";
import { studentProblem } from "../model/student-status";
import { BiodataFields } from "./biodata-fields";

type Props = { unit: string; student: Student; can: BiodataAccess };

/** The long biodata of a pupil, one row per part. Sensitive parts are fetched only when somebody opens them. */
export function StudentBiodata({ unit, student, can }: Props) {
  const [open, setOpen] = useState<BiodataPart>();
  const query = useQuery({
    queryKey: ["student-biodata", unit, student.id],
    queryFn: () => biodata(unit, student.id),
    gcTime: 0,
  });
  const writes = (part: BiodataPart) =>
    student.status === "active" && (part.sensitive ? can.editSensitive : can.edit);
  const close = () => setOpen(undefined);
  return (
    <Card>
      <CardHeader icon={<ClipboardTextIcon />} title={m.bio_title()} />
      <ListState query={query} explain={studentProblem}>
        {(parts) => (
          <ul className="flex flex-col divide-y px-5 pb-2 text-sm">
            {parts
              .filter(({ sensitive }) => !sensitive || can.sensitive)
              .map((part) => (
                <li key={part.key} className="flex min-h-14 items-center gap-3 py-2">
                  <div className="min-w-0 flex-1">
                    <p className="font-medium">{labelOf(part)}</p>
                    <p className="text-muted-foreground tabular">
                      {part.sensitive ? (
                        <span className="inline-flex items-center gap-1">
                          <LockSimpleIcon aria-hidden className="size-3.5 shrink-0" />
                          {m.bio_recorded()}
                        </span>
                      ) : (
                        progress(part)
                      )}
                    </p>
                  </div>
                  {(writes(part) || part.sensitive || part.answers.length > 0) && (
                    <Button
                      size="sm"
                      aria-label={m.bio_action_of({ action: action(part), part: labelOf(part) })}
                      onClick={() => setOpen(part)}
                    >
                      {action(part)}
                    </Button>
                  )}
                </li>
              ))}
          </ul>
        )}
      </ListState>
      {open &&
        (open.sensitive ? (
          <SensitivePart {...{ unit, student, close }} part={open} writes={writes(open)} />
        ) : (
          <Part
            {...{ unit, student, close }}
            part={open}
            writes={writes(open)}
            saved={() => void query.refetch()}
          />
        ))}
    </Card>
  );

  function action(part: BiodataPart) {
    if (part.sensitive) return m.bio_open();
    if (!writes(part)) return m.bio_view();
    return part.answers.length ? m.bio_edit() : m.bio_fill();
  }
}

type PartProps = {
  unit: string;
  student: Student;
  part: BiodataPart;
  writes: boolean;
  close: () => void;
  saved?: () => void;
};

function SensitivePart({ part, ...props }: PartProps) {
  const query = useQuery({
    queryKey: ["student-sensitive-biodata", props.unit, props.student.id, part.key],
    queryFn: () => sensitivePart(props.unit, props.student.id, part.key),
    // Health and income leave memory with the window, and a refocus must not record another read.
    gcTime: 0,
    staleTime: Infinity,
  });
  if (query.data) return <Part {...props} part={query.data} />;
  return (
    <Window title={labelOf(part)} close={props.close}>
      <ListState query={query} explain={studentProblem}>
        {() => null}
      </ListState>
    </Window>
  );
}

function Part({ unit, student, part, writes, close, saved }: PartProps) {
  if (!writes) {
    const items = answered(part);
    return (
      <Window title={labelOf(part)} close={close}>
        {items.length ? <Facts items={items} /> : <p className="text-sm">{m.bio_empty()}</p>}
      </Window>
    );
  }
  return (
    <FormDialog
      wide
      title={labelOf(part)}
      description={m.bio_form_hint()}
      submit={m.period_save()}
      send={(_, form) => savePart(unit, student.id, part, formAnswers(part.fields, form))}
      onSaved={() => {
        toast.success(m.bio_saved({ part: labelOf(part) }));
        saved?.();
        close();
      }}
      onClose={close}
    >
      {(errors, changed) => <BiodataFields {...{ part, errors, changed }} />}
    </FormDialog>
  );
}

function Window({
  title,
  close,
  children,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  return (
    <Dialog open onOpenChange={(next) => !next && close()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <DialogBody>{children}</DialogBody>
      </DialogContent>
    </Dialog>
  );
}
