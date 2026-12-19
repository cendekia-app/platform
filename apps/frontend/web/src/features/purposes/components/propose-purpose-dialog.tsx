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
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import {
  isDuplicatePurposeName,
  isValidPurposeLimit,
  type ProposePurposeInput,
} from "../model/purpose-repository";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  existingNames: string[];
  proposer: string;
  onSubmit: (input: ProposePurposeInput) => void;
};

export function ProposePurposeDialog({
  open,
  onOpenChange,
  existingNames,
  proposer,
  onSubmit,
}: Props) {
  const [name, setName] = useState("");
  const [max, setMax] = useState(0);
  const [reason, setReason] = useState("");

  const duplicate = isDuplicatePurposeName(name, existingNames);
  const canSubmit = Boolean(name.trim()) && !duplicate && isValidPurposeLimit(max);

  const resetAndClose = () => {
    setName("");
    setMax(0);
    setReason("");
    onOpenChange(false);
  };

  const handleSubmit = () => {
    if (!canSubmit) return;
    onSubmit({
      name: name.trim(),
      max: max > 0 ? max : undefined,
      proposer,
      reason: reason.trim() || undefined,
    });
    resetAndClose();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="md">
        <DialogHeader>
          <DialogTitle>{m.purpose_dialog_title()}</DialogTitle>
          <DialogDescription>{m.purpose_dialog_desc()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <div className="flex flex-col gap-4">
            <Field
              label={m.purpose_field_name()}
              error={duplicate ? m.purpose_field_name_duplicate() : undefined}
            >
              <Input
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder={m.purpose_field_name_placeholder()}
              />
            </Field>
            <Field label={m.purpose_field_limit()} hint={m.purpose_field_limit_hint()}>
              <RupiahInput value={max} onValueChange={setMax} />
            </Field>
            <Field label={m.purpose_field_reason()}>
              <Textarea
                value={reason}
                onChange={(event) => setReason(event.target.value)}
                placeholder={m.purpose_field_reason_placeholder()}
              />
            </Field>
          </div>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={resetAndClose}>
            {m.purpose_dialog_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            disabled={!canSubmit}
            onClick={handleSubmit}
          >
            {m.purpose_dialog_submit()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
