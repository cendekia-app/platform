import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { QrCodeIcon } from "@phosphor-icons/react";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { CodeCamera } from "~/components/desk/code-camera";

import { bookFormats, scanned, type Answer, type Scanned } from "../model/loan";

const accept = (raw: string) => (scanned(raw) ? raw : undefined);

/**
 * The one field of the desk. A card or barcode reader types into it and presses Enter; a phone uses its camera. The
 * cursor comes back after every scan, so the next one needs no click.
 */
export function ScanForm({
  label,
  submit,
  busy,
  answer,
  aside,
  onScan,
  onAnswer,
}: {
  label: string;
  submit: string;
  busy: boolean;
  answer: Answer | undefined;
  /** Another way in, beside the camera. */
  aside?: ReactNode;
  onScan: (code: Scanned) => void;
  onAnswer: (answer: Answer | undefined) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [camera, setCamera] = useState(false);
  useEffect(() => {
    if (!busy) input.current?.focus();
  }, [busy]);
  const read = (raw: string) => {
    if (busy) return;
    setCamera(false);
    const code = scanned(raw);
    if (code) onScan(code);
    else onAnswer({ ok: false, text: m.lib_scan_unreadable() });
  };
  return (
    <div className="flex flex-col gap-4 p-5">
      <form
        autoComplete="off"
        className="flex flex-col gap-3 sm:flex-row sm:items-end"
        onSubmit={(event) => {
          event.preventDefault();
          const field = input.current;
          if (!field?.value.trim()) return;
          read(field.value);
          field.value = "";
        }}
      >
        <Field label={label} className="min-w-0 flex-1">
          <Input
            ref={input}
            name="code"
            spellCheck={false}
            autoCapitalize="characters"
            maxLength={60}
            onChange={() => answer && onAnswer(undefined)}
          />
        </Field>
        <Button type="submit" variant="primary" loading={busy}>
          {submit}
        </Button>
      </form>
      <div className="flex flex-wrap gap-2">
        {!camera && (
          <Button
            onClick={() => {
              onAnswer(undefined);
              setCamera(true);
            }}
          >
            <QrCodeIcon aria-hidden />
            {m.lib_camera()}
          </Button>
        )}
        {aside}
      </div>
      {camera && (
        <CodeCamera
          label={label}
          accept={accept}
          formats={bookFormats}
          onRead={read}
          onDenied={() => {
            setCamera(false);
            onAnswer({ ok: false, text: m.lib_camera_denied() });
          }}
          onClose={() => setCamera(false)}
        />
      )}
      {answer && (
        <p
          role={answer.ok ? "status" : "alert"}
          className={answer.ok ? "text-sm text-success-ink" : "text-sm text-destructive-ink"}
        >
          {answer.text}
        </p>
      )}
    </div>
  );
}
