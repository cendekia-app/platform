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
import { Select } from "@cendekia/ui/components/select";
import { useState, type SubmitEvent } from "react";

import { useStaffChange } from "../hooks/use-staff-change";
import { roleInfo, type MemberRole } from "../model/roles";
import { isEmail } from "../model/staff-access";

/** The roles an invitation may carry; the board and guardians join another way. */
const invitable = [
  "principal",
  "operator",
  "treasurer",
  "teller",
  "homeroom_teacher",
  "teacher",
] as const;

/** Invites one staff member who has a position here and no account yet: who, where the invitation goes, which role. */
export function InviteStaff({
  unit,
  people,
  roles,
  onClose,
}: {
  unit: string;
  people: { id: string; fullName: string }[];
  roles: readonly MemberRole[];
  onClose: () => void;
}) {
  const [person, setPerson] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("");
  const [checked, setChecked] = useState(false);
  const save = useStaffChange(unit, onClose);
  const address = email.trim();
  const picked = invitable.find((item) => item === role && roles.includes(item));
  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    setChecked(true);
    if (person && picked && isEmail(address))
      save.mutate({
        action: "invite",
        body: { staffId: person, email: address, roles: [picked] },
      });
  };
  const needed = (missing: boolean) => (checked && missing ? m.entry_required() : undefined);
  return (
    <Dialog open onOpenChange={(open) => !open && !save.isPending && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.entry_invite()}</DialogTitle>
          <DialogDescription>
            {people.length ? m.entry_invite_hint() : m.entry_nobody_left()}
          </DialogDescription>
        </DialogHeader>
        {people.length > 0 && (
          <DialogBody>
            <form id="invite-staff" noValidate className="grid gap-4" onSubmit={submit}>
              <Field label={m.entry_person()} error={needed(!person)}>
                <Select
                  options={people.map((item) => ({ value: item.id, label: item.fullName }))}
                  placeholder={m.entry_select()}
                  value={person}
                  onValueChange={setPerson}
                />
              </Field>
              <Field
                label={m.entry_email()}
                error={
                  needed(!address) ??
                  (checked && !isEmail(address) ? m.entry_email_invalid() : undefined)
                }
              >
                <Input
                  type="email"
                  autoComplete="off"
                  maxLength={254}
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                />
              </Field>
              <Field
                label={m.entry_role()}
                hint={picked && roleInfo(picked)?.summary()}
                error={needed(!picked)}
              >
                <Select
                  options={roles.map((item) => ({
                    value: item,
                    label: roleInfo(item)?.name() ?? item,
                  }))}
                  placeholder={m.entry_select_role()}
                  value={role}
                  onValueChange={setRole}
                />
              </Field>
            </form>
          </DialogBody>
        )}
        <DialogFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={onClose}>
            {people.length ? m.entry_cancel() : m.dialog_close()}
          </Button>
          {people.length > 0 && (
            <Button type="submit" form="invite-staff" variant="primary" loading={save.isPending}>
              {m.entry_invite_send()}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
