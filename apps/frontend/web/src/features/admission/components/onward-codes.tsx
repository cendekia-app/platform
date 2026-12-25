import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody } from "@cendekia/ui/components/dialog";
import { CopyIcon, PrinterIcon } from "@phosphor-icons/react";
import { useState } from "react";
import { toast } from "sonner";

import { Paper, PrintJob } from "~/components/documents/paper";
import { followPage } from "~/lib/admission-paths";

import { codeLines } from "../model/central";
import type { Sending } from "./onward-dialog";
import { NotReady } from "./onward-pupils";

/**
 * The codes, once, beside the names (spec 0057 UX-002). Only the button closes it: a code that is gone can only be
 * replaced by the other school.
 */
export function OnwardCodes({ sending, onClose }: { sending: Sending; onClose: () => void }) {
  const { sent, left, wave } = sending;
  const [printing, print] = useState(false);
  const copy = () =>
    navigator.clipboard.writeText(codeLines(sent)).then(
      () => toast.success(m.onward_codes_copied()),
      () => toast.error(m.onward_codes_not_copied()),
    );
  return (
    <AlertDialog open>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {sent.length
              ? m.onward_sent({ count: formatNumber(sent.length), school: wave.schoolName })
              : m.onward_sent_none()}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {sent.length ? m.onward_codes_about() : m.onward_sent_none_about()}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <DialogBody className="flex flex-col gap-4 pt-0">
          {sent.length > 0 && (
            <>
              <ul className="divide-y rounded-lg bg-subtle px-4 text-sm">
                {sent.map(({ id, name, code }) => (
                  <li
                    key={id}
                    className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5 py-2.5"
                  >
                    <span className="font-medium wrap-anywhere">{name}</span>
                    <span className="font-mono select-all">{code}</span>
                  </li>
                ))}
              </ul>
              <div className="flex flex-wrap gap-2">
                <Button onClick={() => print(true)}>
                  <PrinterIcon aria-hidden />
                  {m.onward_print()}
                </Button>
                <Button onClick={() => void copy()}>
                  <CopyIcon aria-hidden />
                  {m.onward_copy()}
                </Button>
              </div>
            </>
          )}
          <NotReady pupils={left} />
        </DialogBody>
        <AlertDialogFooter>
          <AlertDialogAction asChild>
            <Button variant="primary" onClick={onClose}>
              {m.adm_done()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
      {printing && (
        <PrintJob onDone={() => print(false)}>
          <Paper>
            {sent.map(({ id, name, code }) => (
              <section key={id} className="doc-rule break-inside-avoid py-4">
                <p className="font-bold">{name}</p>
                <p>
                  {m.onward_slip_to({
                    school: wave.schoolName,
                    grade: wave.gradeLevel,
                    year: wave.schoolYear,
                  })}
                </p>
                <p className="mt-2 font-mono text-lg font-bold">{code}</p>
                <p className="mt-1">
                  {m.onward_slip_how({ link: window.location.host + followPage })}
                </p>
              </section>
            ))}
          </Paper>
        </PrintJob>
      )}
    </AlertDialog>
  );
}
