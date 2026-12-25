import { useState, type DragEvent } from "react";

const carriesFiles = (event: DragEvent) => event.dataTransfer.types.includes("Files");

/** Makes an element take dropped files. `over` stays steady while the pointer crosses the element's children. */
export function useFileTarget(onDrop: (files: File[]) => void, disabled = false) {
  const [over, setOver] = useState(false);
  return {
    over: over && !disabled,
    target: {
      onDragOver: (event: DragEvent) => {
        if (!carriesFiles(event)) return;
        // Also when disabled: without this the browser leaves the page to open the file.
        event.preventDefault();
        event.dataTransfer.dropEffect = disabled ? "none" : "copy";
        if (!disabled) setOver(true);
      },
      onDragLeave: (event: DragEvent) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setOver(false);
      },
      onDrop: (event: DragEvent) => {
        event.preventDefault();
        setOver(false);
        if (!disabled && event.dataTransfer.files.length)
          onDrop(Array.from(event.dataTransfer.files));
      },
    },
  };
}
