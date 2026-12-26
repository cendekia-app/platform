import { XMarkIcon } from "@heroicons/react/20/solid";
import { AnimatePresence } from "motion/react";
import * as motion from "motion/react-m";
import type { ReactNode } from "react";

import { EASE } from "../lib/motion";

/** Floating bar that rises from the bottom while rows are selected: count, bulk actions, and clear. */
export function BulkBar({
  count,
  noun = "dipilih",
  actions,
  onClear,
}: {
  count: number;
  noun?: string;
  actions: ReactNode;
  onClear: () => void;
}) {
  return (
    <AnimatePresence>
      {count > 0 && (
        <motion.div
          role="toolbar"
          aria-label="Aksi untuk baris terpilih"
          initial={{ opacity: 0, y: 16 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: 16 }}
          transition={{ duration: 0.2, ease: EASE }}
          className="fixed inset-x-4 bottom-6 z-30 mx-auto flex w-fit items-center gap-3 rounded-lg bg-card py-1.5 pr-1.5 pl-4 shadow-pop ring-hairline"
        >
          <span className="text-sm">
            <span className="font-semibold tabular">{count}</span>{" "}
            <span className="whitespace-nowrap text-muted-foreground max-sm:sr-only">{noun}</span>
          </span>
          <span className="h-5 w-px bg-border" />
          <div className="flex items-center gap-1.5">{actions}</div>
          <button
            type="button"
            aria-label="Batalkan pilihan"
            onClick={onClear}
            className="grid size-8 place-items-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground [&_svg]:size-4"
          >
            <XMarkIcon />
          </button>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
