import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CheckCircleIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { admissionApi } from "../hooks/admission-api";
import { applicationForm } from "../model/form";
import type { Access } from "../model/intake";
import { ApplicationFields } from "./application-fields";
import { FormAnswersList } from "./form-answers";

type Props = {
  unit: string;
  wave: Intake;
  can: Access;
  onSaved: (row: Application) => void;
  onClose: () => void;
};

/** Registers one family at the counter, then shows the number to write on their form and takes the next one. */
export function RegisterSheet({ unit, wave, can, onSaved, onClose }: Props) {
  const [saved, setSaved] = useState<Application>();
  if (saved)
    return (
      <Registered
        {...{ unit, wave, can }}
        row={saved}
        next={() => setSaved(undefined)}
        close={onClose}
      />
    );
  return (
    <Form
      unit={unit}
      wave={wave}
      can={can}
      onSaved={(row) => {
        setSaved(row);
        onSaved(row);
      }}
      onClose={onClose}
    />
  );
}

function Form({ unit, wave, onSaved, onClose }: Props) {
  const [seen, setSeen] = useState<IntakeDocumentsItem[]>([]);
  const [consent, setConsent] = useState(false);
  return (
    <FormDialog
      wide
      title={m.adm_register()}
      submit={m.adm_register_submit()}
      send={async (key, form) => {
        const body = applicationForm(form, seen, wave);
        if (!consent) throw new FormError(m.adm_consent_needed());
        return admissionApi.register(unit, key, wave.id, { ...body, consent });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <ApplicationFields
            wave={wave}
            errors={errors}
            seen={seen}
            onSeen={setSeen}
            changed={changed}
          />
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 rounded-lg bg-subtle px-4 py-3 text-sm">
            <Checkbox
              checked={consent}
              onCheckedChange={(on) => {
                changed();
                setConsent(on === true);
              }}
            />
            {m.adm_consent()}
          </label>
        </>
      )}
    </FormDialog>
  );
}

function Registered({
  unit,
  wave,
  can,
  row,
  next,
  close,
}: {
  unit: string;
  wave: Intake;
  can: Access;
  row: Application;
  next: () => void;
  close: () => void;
}) {
  const missing = wave.documents.length - row.documentsSeen;
  return (
    <Sheet open onOpenChange={(visible) => !visible && close()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.adm_registered()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <output className="flex flex-col items-center gap-2 py-10 text-center">
            <CheckCircleIcon weight="fill" className="size-10 text-success" aria-hidden />
            <p className="mt-2 text-sm text-muted-foreground">{m.adm_registered_number()}</p>
            <p className="text-3xl font-semibold tracking-tight tabular">{row.number}</p>
            <p className="font-medium">{row.name}</p>
            <p className="max-w-sm text-sm text-muted-foreground">
              {missing > 0
                ? m.adm_registered_missing({ count: missing })
                : row.ready
                  ? m.adm_registered_ready()
                  : m.adm_registered_no_score()}
            </p>
          </output>
          <FormAnswersList
            {...{ unit, can }}
            id={row.id}
            read={(sensitive) => admissionApi.answers(unit, row.id, sensitive)}
            writable
          />
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={close}>
            {m.adm_done()}
          </Button>
          <Button className="sm:ml-auto" variant="primary" onClick={next}>
            {m.adm_register_next()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
