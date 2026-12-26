import { m } from "@cendekia/i18n/messages";
import { ArrowUpTrayIcon, PhotoIcon } from "@heroicons/react/24/outline";
import { WarningCircleIcon } from "@phosphor-icons/react";
import { useId, useRef, useState, type ReactNode } from "react";

import { useFileTarget } from "../lib/use-file-target";
import { cn } from "../lib/utils";
import { Button, Spinner } from "./button";
import { FileImage } from "./file-image";

type ImagePickerProps = {
  /** The picture in use: a saved address, or a file not sent yet. */
  value?: string | File | null | undefined;
  alt: string;
  /** What the button does now, "Pilih logo" or "Ganti logo". */
  action: string;
  /** Formats and size limit. An error takes its place, so the row does not grow. */
  hint: ReactNode;
  error?: ReactNode;
  accept?: string;
  /** A round frame crops to fill (a face); a square one shows the whole picture (a logo). */
  shape?: "square" | "round";
  /** The picture is being sent: the chosen file shows at once, dimmed, with a spinner over it. */
  busy?: boolean;
  /** Receives any chosen or dropped file; the owner checks it and passes `error` back. */
  onPick: (file: File) => void;
  onRemove?: (() => void) | undefined;
};

/**
 * Picks one picture. The frame previews it and takes a click or a drop; the button beside it is the single stop for
 * keyboards and screen readers. Without a picture the frame is dashed, the same sign FileDrop uses for "put it here".
 */
export function ImagePicker({
  value,
  alt,
  action,
  hint,
  error,
  accept = "image/png,image/jpeg",
  shape = "square",
  busy = false,
  onPick,
  onRemove,
}: ImagePickerProps) {
  const note = useId();
  const input = useRef<HTMLInputElement>(null);
  const [picked, setPicked] = useState<File>();
  const pick = (file: File | undefined) => {
    if (!file || busy) return;
    setPicked(file);
    onPick(file);
  };
  const { over, target } = useFileTarget((files) => pick(files[0]), busy);
  const shown = busy && picked ? picked : value;

  return (
    <div data-slot="image-picker" className="flex min-w-0 items-center gap-4" {...target}>
      {/* A larger target for the button beside it. A label opens the picker natively and adds no second tab stop. */}
      <label
        className={cn(
          "group/frame relative grid size-20 shrink-0 cursor-pointer place-items-center overflow-hidden border transition-[background-color,border-color] duration-150",
          shape === "round" ? "rounded-full" : "rounded-xl",
          shown
            ? "bg-card"
            : "border-dashed border-border-strong bg-subtle pointer-fine:hover:border-faint-foreground",
          error && "border-destructive",
          over && "border-primary bg-primary-soft",
          busy && "pointer-events-none",
        )}
      >
        <Picture shown={shown} alt={alt} round={shape === "round"} over={over} />
        {shown && !busy && <ReplaceSign over={over} />}
        {busy && (
          <span aria-hidden className="absolute inset-0 grid place-items-center bg-card/75">
            <Spinner />
          </span>
        )}
        <input
          ref={input}
          type="file"
          accept={accept}
          disabled={busy}
          aria-label={action}
          className="hidden"
          onChange={(event) => {
            pick(event.target.files?.[0]);
            // The same file can be chosen again after a failed try.
            event.target.value = "";
          }}
        />
      </label>
      <div className="flex min-w-0 flex-1 flex-col items-start gap-2">
        <div className="flex flex-wrap gap-2">
          <Button loading={busy} aria-describedby={note} onClick={() => input.current?.click()}>
            {action}
          </Button>
          {onRemove && (
            <Button variant="ghost" disabled={busy} onClick={onRemove}>
              {m.account_remove()}
            </Button>
          )}
        </div>
        <Note id={note} hint={hint} error={error} />
      </div>
    </div>
  );
}

/** The chosen file, the saved picture, or the sign that one can go here. */
function Picture({
  shown,
  alt,
  round,
  over,
}: {
  shown: File | ImagePickerProps["value"];
  alt: string;
  round: boolean;
  over: boolean;
}) {
  const image = cn("size-full", round ? "object-cover" : "object-contain p-2");
  if (shown instanceof File) return <FileImage file={shown} alt={alt} className={image} />;
  if (shown) return <img src={shown} alt={alt} referrerPolicy="no-referrer" className={image} />;
  return (
    <PhotoIcon
      aria-hidden
      className={cn("size-6", over ? "text-primary-ink" : "text-faint-foreground")}
    />
  );
}

/** Shows on hover and while a file is held above the picture that it can be replaced. */
function ReplaceSign({ over }: { over: boolean }) {
  return (
    <span
      aria-hidden
      className={cn(
        "absolute inset-0 grid place-items-center bg-foreground/10 opacity-0 transition-opacity duration-150 pointer-fine:group-hover/frame:opacity-100",
        over && "opacity-100",
      )}
    >
      <span className="grid size-8 place-items-center rounded-full bg-card shadow-raised">
        <ArrowUpTrayIcon className="size-4" />
      </span>
    </span>
  );
}

function Note({ id, hint, error }: { id: string } & Pick<ImagePickerProps, "hint" | "error">) {
  return (
    <p
      id={id}
      role={error ? "alert" : undefined}
      className={cn(
        "flex items-start gap-1.5 text-sm",
        error ? "text-destructive-ink" : "text-muted-foreground",
      )}
    >
      {error && <WarningCircleIcon aria-hidden className="mt-0.5 size-4 shrink-0" />}
      {error || hint}
    </p>
  );
}
