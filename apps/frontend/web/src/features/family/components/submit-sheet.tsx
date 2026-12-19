import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";
import { toast } from "sonner";

/** Handing in student work (a task or practice set): an answer, optional files, then submit. */
export function SubmitSheet({
  open,
  onOpenChange,
  title,
  onSave,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  onSave: () => void;
}) {
  const [text, setText] = useState("");
  const [files, setFiles] = useState<File[]>([]);

  const [error, setError] = useState<string>();
  const close = (next: boolean) => {
    if (!next) {
      setText("");
      setFiles([]);
      setError(undefined);
    }
    onOpenChange(next);
  };
  const handleFiles = (next: File[]) => {
    const valid = next.filter((file) => file.size <= 5 * 1024 * 1024);
    setError(valid.length === next.length ? undefined : m.portal_oversize());
    setFiles(valid);
  };
  const handleSubmit = () => {
    if (!text.trim() && files.length === 0) return;
    onSave();
    toast.success(m.portal_sent_to_the_teacher(), { description: title });

    close(false);
  };

  return (
    <Sheet open={open} onOpenChange={close}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-4">
            <Field label={m.portal_answer()}>
              <Textarea value={text} onChange={(event) => setText(event.target.value)} rows={6} />
            </Field>
            <Field label={m.portal_files()} error={error} hint={m.portal_optional()}>
              <FileDrop files={files} onFiles={handleFiles} hint={m.portal_attachment_hint()} />
            </Field>
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={() => close(false)}>
            {m.family_cancel()}
          </Button>
          <Button
            variant="primary"
            className="ml-auto"
            disabled={!text.trim() && files.length === 0}
            onClick={handleSubmit}
          >
            {m.family_submit_answer()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
