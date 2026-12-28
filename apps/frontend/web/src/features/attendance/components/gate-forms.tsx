import type { GateDevice, GatePolicy } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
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
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";
import { toast } from "sonner";

import { FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { formText } from "~/lib/form-text";
import { useRepositories } from "~/providers/repositories";

import { gateSecret } from "../model/scans";

type Actions = { unit: string; refresh: () => void; close: () => void };

export function EnrolReader({ unit, refresh, close }: Actions) {
  const { gate } = useRepositories();
  const [machine, setMachine] = useState(false);
  const [secrets] = useState(() => ({ machine: gateSecret(32), kiosk: gateSecret(8) }));
  const [created, setCreated] = useState(false);
  const kind = machine ? "machine" : "kiosk";
  const secret = secrets[kind];
  if (created)
    return (
      <Dialog open onOpenChange={close}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{machine ? m.gate_machine_url() : m.gate_code()}</DialogTitle>
            <DialogDescription>
              {machine
                ? m.gate_machine_hint()
                : m.gate_pair_hint({ address: window.location.origin + "/kiosk" })}
            </DialogDescription>
          </DialogHeader>
          <DialogBody>
            <p className="rounded-md bg-subtle p-4 text-base font-semibold wrap-anywhere tabular-nums select-all">
              {machine ? gate.callback(secret) : secret}
            </p>
            <p className="mt-3 text-sm text-muted-foreground">{m.gate_private()}</p>
          </DialogBody>
          <DialogFooter>
            <Button onClick={close}>{m.gate_close()}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  return (
    <FormDialog
      title={m.gate_new()}
      submit={m.gate_add()}
      onClose={close}
      send={(key, form) =>
        gate.add(unit, key, {
          label: formText(form, "label"),
          kind,
          secret,
          ...(machine ? { cloudId: formText(form, "cloud") } : {}),
        })
      }
      onSaved={() => {
        refresh();
        setCreated(true);
      }}
    >
      {(errors, changed) => (
        <>
          <Field label={m.gate_reader_name()} error={errors.label}>
            <Input
              name="label"
              required
              maxLength={60}
              pattern=".*\S.*"
              placeholder={m.gate_reader_example()}
            />
          </Field>
          <Field label={m.gate_reader_kind()}>
            <ChoiceGroup
              value={kind}
              onValueChange={(v) => {
                setMachine(v === "machine");
                changed();
              }}
            >
              <ChoiceItem value="kiosk">{m.gate_kiosk()}</ChoiceItem>
              <ChoiceItem value="machine">{m.gate_machine()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
          {machine && (
            <Field label={m.gate_cloud()} hint={m.gate_cloud_hint()} error={errors.cloud}>
              <Input name="cloud" required maxLength={64} pattern="[A-Za-z0-9_\-]+" />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}

export function GateRules({ unit, policy, refresh, close }: Actions & { policy: GatePolicy }) {
  const { gate } = useRepositories();
  return (
    <FormDialog
      title={m.gate_change()}
      submit={m.gate_save()}
      onClose={close}
      send={(_, form) =>
        gate.policy(unit, policy.version, {
          lateAfter: formText(form, "late"),
          shareWithFamily: form.has("share"),
        })
      }
      onSaved={() => {
        refresh();
        close();
        toast.success(m.gate_saved());
      }}
    >
      {(errors) => (
        <>
          <Field label={m.gate_late()} hint={m.gate_late_hint()} error={errors.late}>
            <Input name="late" type="time" defaultValue={policy.lateAfter} />
          </Field>
          <label className="flex min-h-11 items-center gap-3 text-sm">
            <Checkbox name="share" defaultChecked={policy.shareWithFamily} />
            {m.gate_family()}
          </label>
        </>
      )}
    </FormDialog>
  );
}

export function RevokeReader({ unit, device, refresh, close }: Actions & { device: GateDevice }) {
  const { gate } = useRepositories();
  const command = useCommand({
    send: () => gate.revoke(unit, device),
    done: () => {
      refresh();
      close();
      toast.success(m.gate_removed());
    },
  });
  return (
    <AlertDialog open onOpenChange={close}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle className="wrap-anywhere">
            {m.gate_revoke_ask({ device: device.label })}
          </AlertDialogTitle>
          <AlertDialogDescription>{m.gate_revoke_detail()}</AlertDialogDescription>
        </AlertDialogHeader>
        {command.failure && <p role="alert">{command.failure}</p>}
        <DialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="danger" loading={command.busy} onClick={() => command.run(undefined)}>
            {m.gate_revoke()}
          </Button>
        </DialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
