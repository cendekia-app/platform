import { m } from "@cendekia/i18n/messages";
import { ArrowUpTrayIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { WarningCircleIcon } from "@phosphor-icons/react";
import { useRef, useState } from "react";

import { accepts, fileKind, fileSize } from "../lib/file-rules";
import { useFileTarget } from "../lib/use-file-target";
import { cn } from "../lib/utils";
import { Button } from "./button";
import { useFieldControl } from "./field";
import { FileImage } from "./file-image";

type FileDropProps = {
  files: File[];
  onFiles: (files: File[]) => void;
  accept?: string;
  /** Formats and size limit, in words. */
  hint?: string;
  /** Files above this are refused with a message; the rest are kept. */
  maxBytes?: number;
  /** Off for one file: a new choice replaces it, and the zone gives way to the file. */
  multiple?: boolean;
  disabled?: boolean;
  className?: string;
};

/** Drop zone for evidence files (receipts, letters). Keeps the chosen files listed with size and a remove button. */
export function FileDrop({
  files,
  onFiles,
  accept = "image/*,application/pdf",
  hint = m.file_drop_hint(),
  maxBytes = Infinity,
  multiple = true,
  disabled = false,
  className,
}: FileDropProps) {
  const input = useRef<HTMLInputElement>(null);
  const [refused, setRefused] = useState<string>();
  const add = (picked: File[]) => {
    if (disabled || !picked.length) return;
    const wrong = picked.find((file) => !accepts(file, accept));
    const large = picked.find((file) => file.size > maxBytes);
    setRefused(
      wrong
        ? m.file_drop_wrong_type({ name: wrong.name })
        : large && m.file_drop_too_large({ name: large.name, size: fileSize(maxBytes) }),
    );
    const good = picked.filter((file) => accepts(file, accept) && file.size <= maxBytes);
    if (good.length) onFiles(multiple ? [...files, ...good] : good.slice(-1));
  };
  const { over, target } = useFileTarget(add, disabled);
  const open = () => input.current?.click();
  const field = useFieldControl({});
  const single = !multiple && files.length > 0;

  return (
    <div data-slot="file-drop" className={cn("flex flex-col gap-2", className)} {...target}>
      {!single && (
        <button
          {...field}
          type="button"
          disabled={disabled}
          onClick={open}
          className={cn(
            "flex min-h-18 w-full items-center gap-3 rounded-lg border border-dashed px-4 py-3 text-left text-sm transition-[background-color,border-color] duration-150 outline-none focus-visible:shadow-focus enabled:active:bg-muted disabled:cursor-not-allowed disabled:opacity-60",
            over
              ? "border-primary bg-primary-soft"
              : "border-border-strong bg-subtle pointer-fine:enabled:hover:border-faint-foreground",
          )}
        >
          <span
            aria-hidden
            className={cn(
              "grid size-10 shrink-0 place-items-center rounded-lg bg-card shadow-raised transition-transform duration-150 motion-reduce:transition-none",
              over ? "-translate-y-0.5 text-primary-ink" : "text-muted-foreground",
            )}
          >
            <ArrowUpTrayIcon className="size-4.5" />
          </span>
          <span className="min-w-0">
            <span className="block font-medium">{over ? m.file_drop_release() : <Prompt />}</span>
            <span className="mt-0.5 block text-muted-foreground">{hint}</span>
          </span>
        </button>
      )}
      <input
        ref={input}
        type="file"
        multiple={multiple}
        disabled={disabled}
        accept={accept}
        className="hidden"
        onChange={(event) => {
          add(Array.from(event.target.files ?? []));
          // The same file can be chosen again after it was removed.
          event.target.value = "";
        }}
      />
      {refused && (
        <p role="alert" className="flex items-start gap-1.5 text-sm text-destructive-ink">
          <WarningCircleIcon aria-hidden className="mt-0.5 size-4 shrink-0" />
          <span className="min-w-0 wrap-anywhere">{refused}</span>
        </p>
      )}
      {files.length > 0 && (
        <ul className="flex flex-col gap-1.5">
          {files.map((file, index) => (
            <ChosenFile
              key={`${file.name}-${String(file.size)}-${String(file.lastModified)}-${String(index)}`}
              file={file}
              over={single && over}
              disabled={disabled}
              onReplace={single ? open : undefined}
              onRemove={() => {
                setRefused(undefined);
                onFiles(files.filter((_, at) => at !== index));
              }}
            />
          ))}
        </ul>
      )}
    </div>
  );
}

function ChosenFile({
  file,
  over,
  disabled,
  onReplace,
  onRemove,
}: {
  file: File;
  over: boolean;
  disabled: boolean;
  /** Only when a single file is asked for: a new choice takes its place. */
  onReplace: (() => void) | undefined;
  onRemove: () => void;
}) {
  return (
    <li
      className={cn(
        "flex items-center gap-3 rounded-lg bg-card p-2 text-sm ring-hairline transition-[opacity,transform,background-color] duration-200 motion-reduce:transition-none starting:translate-y-1 starting:opacity-0",
        over && "bg-primary-soft",
      )}
    >
      <span
        aria-hidden
        className="grid size-10 shrink-0 place-items-center overflow-hidden rounded-md bg-subtle text-xs font-semibold text-muted-foreground"
      >
        {file.type.startsWith("image/") ? (
          <FileImage file={file} alt="" className="size-full object-cover" />
        ) : (
          fileKind(file.name)
        )}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate font-medium" title={file.name}>
          {file.name}
        </span>
        <span className="block text-xs text-muted-foreground tabular">{fileSize(file.size)}</span>
      </span>
      {onReplace && (
        <Button variant="ghost" disabled={disabled} onClick={onReplace}>
          {m.file_drop_replace()}
        </Button>
      )}
      <Button
        variant="ghost"
        size="icon"
        aria-label={m.file_drop_remove({ name: file.name })}
        disabled={disabled}
        onClick={onRemove}
      >
        <XMarkIcon aria-hidden />
      </Button>
    </li>
  );
}

/** A phone cannot drag a file in, so it is only asked to choose one. */
function Prompt() {
  return (
    <>
      <span className="pointer-coarse:hidden">{m.file_drop_select()}</span>
      <span className="hidden pointer-coarse:inline">{m.file_drop_choose()}</span>
    </>
  );
}
