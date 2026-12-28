import type { Graduation } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import {
  CalculatorIcon,
  DotsThreeIcon,
  PaperPlaneTiltIcon,
  SealCheckIcon,
} from "@phosphor-icons/react";

import { ExportMenu } from "~/components/data-transfer/export-menu";

import type { OfficeAccess } from "../model/access";
import { graduationTable } from "../model/graduation";
import type { GraduationStep } from "./graduation-dialogs";

/** What this person may do next with a graduation. The step that finishes their part is the primary one. */
export function GraduationActions({
  g,
  can,
  onAsk,
}: {
  g: Graduation;
  can: OfficeAccess;
  onAsk: (step: GraduationStep) => void;
}) {
  const issued = g.state === "issued";
  const editable = g.state === "draft" && can.write;
  const reopen = issued && can.approve;
  const step = (next: "submit" | "issue") => () => onAsk(g.complete ? next : "missing");
  return (
    <>
      {editable && (
        <Button className="max-sm:hidden" onClick={() => onAsk("fill")}>
          <CalculatorIcon aria-hidden />
          {m.ofc_fill()}
        </Button>
      )}
      {g.pupils.length > 0 && !editable && (
        <ExportMenu
          subject={m.ofc_graduation_of({ year: g.schoolYear }).toLowerCase()}
          table={() => graduationTable(g)}
        />
      )}
      {g.state === "submitted" && can.approve && (
        <Button onClick={() => onAsk("return")}>{m.ofc_return()}</Button>
      )}
      {!issued && can.approve ? (
        <Button variant="primary" onClick={step("issue")}>
          <SealCheckIcon aria-hidden />
          {m.ofc_issue()}
        </Button>
      ) : (
        editable && (
          <Button variant="primary" onClick={step("submit")}>
            <PaperPlaneTiltIcon aria-hidden />
            {m.ofc_submit()}
          </Button>
        )
      )}
      {(editable || reopen) && <More {...{ editable, reopen, onAsk }} />}
    </>
  );
}

function More({
  editable,
  reopen,
  onAsk,
}: {
  editable: boolean;
  reopen: boolean;
  onAsk: (step: GraduationStep) => void;
}) {
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button size="icon" className="flex-none!" aria-label={m.ofc_more()}>
          <DotsThreeIcon weight="bold" aria-hidden />
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        {editable && (
          <>
            <MenuItem className="sm:hidden" onSelect={() => onAsk("fill")}>
              {m.ofc_fill()}
            </MenuItem>
            <MenuItem onSelect={() => onAsk("subjects")}>{m.ofc_subjects_edit()}</MenuItem>
            <MenuItem onSelect={() => onAsk("import")}>{m.ofc_marks_import()}</MenuItem>
            <MenuItem onSelect={() => onAsk("setup")}>{m.ofc_setup_edit()}</MenuItem>
          </>
        )}
        {reopen && <MenuItem onSelect={() => onAsk("return")}>{m.ofc_reopen()}</MenuItem>}
      </MenuContent>
    </Menu>
  );
}
