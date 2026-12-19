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
import { useState } from "react";

import type { Member } from "../model/access-repository";
import type { MembershipRefusal } from "../model/refusal";
import { roleInfo, type MemberRole } from "../model/roles";
import { RefusalNotice } from "./refusal-notice";

type Props = {
  member: Member;
  /** Only the roles the caller may give (spec 0005 FR-013). */
  grantable: readonly MemberRole[];
  saving: boolean;
  refusal: MembershipRefusal | null;
  onSave: (roles: MemberRole[]) => void;
  onClose: () => void;
};

const same = (a: readonly string[], b: readonly string[]) =>
  a.length === b.length && a.every((role) => b.includes(role));

/** The role picker for one member: a checkbox per grantable role, each with its one line. */
export function RoleSheet({ member, grantable, saving, refusal, onSave, onClose }: Props) {
  const [picked, setPicked] = useState<MemberRole[]>(member.roles);
  const name = member.name ?? m.access_unnamed();
  const toggle = (role: MemberRole, on: boolean) =>
    setPicked((current) => (on ? [...current, role] : current.filter((r) => r !== role)));
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.access_change_roles()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <p className="text-sm text-muted-foreground">{m.access_sheet_help({ name })}</p>
          <ul className="flex flex-col gap-1">
            {grantable.map((role) => {
              const info = roleInfo(role);
              if (!info) return null;
              return (
                <li key={role}>
                  <label
                    htmlFor={`role-${role}`}
                    className="flex cursor-pointer items-start gap-3 rounded-lg px-2 py-2.5 hover:bg-subtle"
                  >
                    <Checkbox
                      id={`role-${role}`}
                      className="mt-0.5"
                      checked={picked.includes(role)}
                      onCheckedChange={(on) => toggle(role, on === true)}
                    />
                    <span className="flex flex-col gap-0.5">
                      <span className="text-sm font-medium">{info.name()}</span>
                      <span className="text-sm text-muted-foreground">{info.summary()}</span>
                    </span>
                  </label>
                </li>
              );
            })}
          </ul>
          {picked.length === 0 && (
            <p className="text-sm text-muted-foreground">{m.access_pick_one()}</p>
          )}
          {refusal && <RefusalNotice refusal={refusal} />}
        </SheetBody>
        <SheetFooter className="flex-wrap">
          <Button variant="ghost" onClick={onClose}>
            {m.access_cancel()}
          </Button>
          <Button
            variant="primary"
            loading={saving}
            disabled={picked.length === 0 || same(picked, member.roles)}
            onClick={() => onSave(picked)}
          >
            {m.access_sheet_save()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
