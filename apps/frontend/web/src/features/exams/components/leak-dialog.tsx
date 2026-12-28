import type { ExamSeatProgress } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Notice } from "@cendekia/ui/components/notice";
import { useState } from "react";

import { useCommand } from "~/components/forms/use-command";
import { findMark, type Found } from "~/lib/screen-mark";

/** The picture stays on this device: the search runs in the page. */
async function search(file: File, pupils: readonly ExamSeatProgress[]): Promise<Found> {
  const picture = await createImageBitmap(file);
  const { width, height } = picture;
  const pen = new OffscreenCanvas(width, height).getContext("2d");
  if (!pen) throw new Error("no canvas");
  pen.drawImage(picture, 0, 0);
  picture.close();
  const traces = pupils.flatMap(({ seat }) => (seat ? [seat.trace] : []));
  return findMark(pen.getImageData(0, 0, width, height), traces);
}

/** Finds the pupil whose screen a leaked screenshot shows, by the hidden mark of a guarded exam. */
export function LeakDialog({
  pupils,
  onClose,
}: {
  pupils: readonly ExamSeatProgress[];
  onClose: () => void;
}) {
  const [files, setFiles] = useState<File[]>([]);
  const [found, find] = useState<Found>();
  const command = useCommand<File, Found>({
    send: (_, file) => search(file, pupils),
    done: find,
  });
  const [file] = files;
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.exm_leak()}</DialogTitle>
          <DialogDescription>{m.exm_leak_about()}</DialogDescription>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-5">
          <FileDrop
            multiple={false}
            accept="image/*"
            hint={m.exm_leak_hint()}
            files={files}
            onFiles={(next) => {
              setFiles(next);
              find(undefined);
              command.changed();
            }}
          />
          {command.failure && (
            <p role="alert" className="text-sm text-destructive-ink">
              {m.exm_leak_broken()}
            </p>
          )}
          <output>{found && <Result found={found} pupils={pupils} />}</output>
          {file && !found && (
            <Button
              variant="primary"
              className="min-h-11"
              loading={command.busy}
              onClick={() => command.run(file)}
            >
              {m.exm_leak_search()}
            </Button>
          )}
        </DialogBody>
      </DialogContent>
    </Dialog>
  );
}

function Result({ found, pupils }: { found: Found; pupils: readonly ExamSeatProgress[] }) {
  if (found.how === "nothing")
    return <Notice title={m.exm_leak_nothing()}>{m.exm_leak_nothing_about()}</Notice>;
  if (found.how === "other")
    return <Notice title={m.exm_leak_other()}>{m.exm_leak_other_about()}</Notice>;
  const name = pupils.find(({ seat }) => seat?.trace === found.trace)?.name ?? "";
  return (
    <Notice tone="warning" title={m.exm_leak_pupil({ name })}>
      {m.exm_leak_pupil_about()}
    </Notice>
  );
}
