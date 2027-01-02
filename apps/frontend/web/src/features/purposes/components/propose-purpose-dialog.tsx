import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import { purposeNameError, type SavingsPurpose } from "../model/purpose-repository";

const nameErrors = {
  short: m.purpose_field_name_short,
  taken: m.purpose_field_name_duplicate,
} as const;

export function ProposePurposeDialog({
  unit,
  existing,
  onClose,
  onProposed,
}: {
  unit: string;
  existing: SavingsPurpose[];
  onClose: () => void;
  onProposed: () => void;
}) {
  const { purposes } = useRepositories();
  const [name, setName] = useState("");
  const [maxAmount, setMaxAmount] = useState(0);
  const [tried, setTried] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const write = useCashWrite<SavingsPurpose>(unit, (saved) => {
    toast.success(m.purpose_toast_proposed(), {
      description: m.purpose_toast_status_desc({ name: saved.name }),
    });
    onProposed();
    onClose();
  });
  const problem = purposeNameError(name, existing);
  const shownProblem = problem === "taken" || tried ? problem : null;

  const submit = () => {
    setTried(true);
    if (problem) {
      nameRef.current?.focus();
      return;
    }
    write.send((headers) =>
      purposes.propose({ name: name.trim(), ...(maxAmount > 0 && { maxAmount }) }, headers),
    );
  };

  return (
    <Dialog open onOpenChange={(open) => !open && !write.busy && onClose()}>
      <DialogContent size="md">
        <DialogHeader>
          <DialogTitle>{m.purpose_dialog_title()}</DialogTitle>
          <DialogDescription>{m.purpose_dialog_desc()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <fieldset disabled={write.busy} className="flex min-w-0 flex-col gap-4">
            <Field
              label={m.purpose_field_name()}
              error={shownProblem ? nameErrors[shownProblem]() : undefined}
            >
              <Input
                ref={nameRef}
                value={name}
                maxLength={60}
                onChange={(event) => setName(event.target.value)}
                placeholder={m.purpose_field_name_placeholder()}
              />
            </Field>
            <Field label={m.purpose_field_limit()} hint={m.purpose_field_limit_hint()}>
              <RupiahInput value={maxAmount} onValueChange={setMaxAmount} />
            </Field>
          </fieldset>
          <CashWriteState write={write} />
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={write.busy} onClick={onClose}>
            {m.purpose_dialog_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            loading={write.busy && !write.retry}
            onClick={submit}
          >
            <PaperPlaneTiltIcon aria-hidden />
            {m.purpose_dialog_submit()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
