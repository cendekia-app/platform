import { m } from "@cendekia/i18n/messages";
import { ArrowUpTrayIcon, DocumentIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { useRef, useState } from "react";

import { cn } from "../lib/utils";

/** Drop zone for evidence files (receipts, letters). Keeps the chosen files listed with size and a remove button. */
export function FileDrop({
  files,
  onFiles,
  accept = "image/*,application/pdf",
  hint = m.file_drop_hint(),
  disabled = false,
  className,
}: {
  files: File[];
  onFiles: (files: File[]) => void;
  accept?: string;
  hint?: string;
  disabled?: boolean;
  className?: string;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);
  const add = (list: FileList | null) => {
    if (!disabled && list) onFiles([...files, ...Array.from(list)]);
  };

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <button
        type="button"
        disabled={disabled}
        onClick={() => input.current?.click()}
        onDragOver={(e) => {
          if (disabled) return;
          e.preventDefault();
          setOver(true);
        }}
        onDragLeave={() => setOver(false)}
        onDrop={(e) => {
          e.preventDefault();
          setOver(false);
          add(e.dataTransfer.files);
        }}
        className={cn(
          "flex flex-col items-center gap-1.5 rounded-lg border border-dashed px-4 py-6 text-sm transition-colors outline-none focus-visible:shadow-focus disabled:cursor-not-allowed disabled:opacity-60",
          over ? "border-primary bg-primary-soft" : "bg-subtle hover:border-faint-foreground",
        )}
      >
        <ArrowUpTrayIcon className="size-5 text-faint-foreground" aria-hidden />
        <span className="font-medium">{m.file_drop_select()}</span>
        <span className="text-xs text-muted-foreground">{hint}</span>
      </button>
      <input
        ref={input}
        type="file"
        multiple
        disabled={disabled}
        accept={accept}
        className="sr-only"
        tabIndex={-1}
        onChange={(e) => add(e.target.files)}
      />
      {files.length > 0 && (
        <ul className="flex flex-col gap-1">
          {files.map((f, i) => (
            <li
              key={`${f.name}-${String(f.size)}-${String(f.lastModified)}-${String(i)}`}
              className="flex items-center gap-2 rounded-md bg-card px-2.5 py-2 text-sm ring-hairline"
            >
              <DocumentIcon className="size-4 text-faint-foreground" aria-hidden />
              <span className="min-w-0 flex-1 truncate">{f.name}</span>
              <span className="text-xs text-faint-foreground tabular">
                {Math.max(1, Math.round(f.size / 1024))} KB
              </span>
              <button
                type="button"
                aria-label={m.file_drop_remove({ name: f.name })}
                disabled={disabled}
                onClick={() => onFiles(files.filter((_, k) => k !== i))}
                className="grid size-6 place-items-center rounded-sm text-muted-foreground hover:bg-muted disabled:opacity-50 [&_svg]:size-3.5"
              >
                <XMarkIcon />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
