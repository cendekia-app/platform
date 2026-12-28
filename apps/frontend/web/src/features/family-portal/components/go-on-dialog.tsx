import type { OnwardChild, OnwardWave } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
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
import { Tag } from "@cendekia/ui/components/tag";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { CodeCard } from "~/components/display/code-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { followLink } from "~/lib/admission-paths";

import { childOnwardQuery, sendOnward } from "../hooks/child-api";
import { dayText } from "../model/onward";

/** Sends the child with one consent, then shows the code once (0057 FR-005, UX-003). */
export function GoOnDialog({
  child,
  name,
  waves,
  onClose,
}: {
  child: string;
  name: string;
  waves: readonly OnwardWave[];
  onClose: () => void;
}) {
  const client = useQueryClient();
  // The list behind the window changes once the child is sent, so the window keeps what it opened with.
  const [offered] = useState(waves);
  const [picked, pick] = useState(offered.length === 1 ? offered[0]?.id : undefined);
  const [consent, setConsent] = useState(false);
  const [code, setCode] = useState<string>();
  const wave = offered.find(({ id }) => id === picked);
  if (code) return <Sent name={name} code={code} wave={wave} onClose={onClose} />;
  return (
    <FormDialog<OnwardChild>
      title={m.go_on_send({ name })}
      description={m.go_on_about()}
      submit={m.apply_send()}
      send={(key) => {
        if (!wave) throw new FormError(m.apply_pick_wave());
        if (!consent) throw new FormError(m.apply_consent_needed());
        return sendOnward(child, key, wave);
      }}
      onSaved={({ code: made, ...next }) => {
        // The code opens the application without an account, so it never enters the cache.
        client.setQueryData(childOnwardQuery(child).queryKey, next);
        setCode(made);
      }}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Field label={m.apply_wave()}>
            <ChoiceGroup
              value={picked ?? ""}
              onValueChange={(id) => {
                changed();
                setConsent(false);
                pick(id);
              }}
            >
              {offered.map((option) => (
                <ChoiceItem key={option.id} value={option.id}>
                  <span className="flex flex-wrap items-center gap-2 font-medium">
                    {option.schoolName}
                    {option.ownPupils && <Tag>{m.onward_own()}</Tag>}
                  </span>
                  <span className="block text-muted-foreground">
                    {m.onward_wave_line({
                      wave: option.name,
                      grade: option.gradeLevel,
                      year: option.schoolYear,
                      date: dayText(option.endsOn),
                    })}
                  </span>
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          {wave && (
            <label className="flex min-h-11 cursor-pointer items-start gap-2.5 rounded-lg bg-subtle px-4 py-3 text-sm">
              <Checkbox
                className="mt-0.5"
                checked={consent}
                onCheckedChange={(on) => {
                  changed();
                  setConsent(on === true);
                }}
              />
              {m.go_on_consent({ school: wave.schoolName })}
            </label>
          )}
        </>
      )}
    </FormDialog>
  );
}

function Sent({
  name,
  code,
  wave,
  onClose,
}: {
  name: string;
  code: string;
  wave: OnwardWave | undefined;
  onClose: () => void;
}) {
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.go_on_sent({ name })}</DialogTitle>
          <DialogDescription>{m.go_on_code_about()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <CodeCard code={code} />
        </DialogBody>
        <DialogFooter>
          <Button className="pointer-coarse:min-h-11" onClick={onClose}>
            {m.go_on_done()}
          </Button>
          {!!wave?.documents.length && (
            <Button asChild variant="primary" className="pointer-coarse:min-h-11">
              <a href={followLink(code)}>{m.go_on_photos()}</a>
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
