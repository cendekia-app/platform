import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Menu,
  MenuContent,
  MenuItem,
  MenuLabel,
  MenuSeparator,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { ArrowDownTrayIcon, ChevronDownIcon } from "@heroicons/react/20/solid";
import { useRef } from "react";
import { toast } from "sonner";

import { downloadDoc, downloadPdf, scrapeTable } from "~/lib/document-export";
import { downloadTable, type ExportTable } from "~/lib/spreadsheet";

export type ExportKind = "data" | "document";
type Format = { key: "csv" | "xlsx" | "pdf" | "doc"; label: string; ext: string };

/** Data exports support CSV, Excel, and PDF. Document exports support Word and PDF. */
const FORMATS: Record<ExportKind, readonly Format[]> = {
  data: [
    { key: "csv", label: "CSV", ext: ".csv" },
    { key: "xlsx", label: "Excel", ext: ".xlsx" },
    { key: "pdf", label: "PDF", ext: ".pdf" },
  ],
  document: [
    { key: "doc", label: "Word", ext: ".doc" },
    { key: "pdf", label: "PDF", ext: ".pdf" },
  ],
};

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** Writes `t` in format `f` under `name` and says so; only CSV and Excel can fail, as they load ExcelJS. */
function download(f: Format, t: ExportTable, subject: string, name: string) {
  const saved = () =>
    toast.success(m.kit_export_saved({ subject: cap(subject) }), {
      description: `${name}${f.ext}`,
    });
  if (f.key === "pdf" || f.key === "doc") {
    (f.key === "pdf" ? downloadPdf : downloadDoc)(cap(subject), t, name);
    saved();
    return;
  }
  void downloadTable(t, name, f.key).then(
    () =>
      toast.success(m.kit_export_rows({ count: t.rows.length, subject }), {
        description: `${name}${f.ext}`,
      }),
    () => toast.error(m.kit_export_failed(), { description: m.kit_export_failed_hint() }),
  );
}

/**
 * The one export control: a button with a chevron that opens the formats for its kind, so the formats never differ
 * from page to page. `table` gives the rows behind the page (`filtered` asks for the rows on screen); without it the
 * nearest table to the button is read.
 */
export function ExportMenu({
  subject,
  kind = "data",
  label = m.kit_export(),
  filtered,
  compact = false,
  table,
}: {
  /** What is exported, for the file name and the toast ("rekap presensi"). */
  subject: string;
  kind?: ExportKind;
  label?: string;
  /** Offer "Tampilan ini" next to "Semua data" when the page has filters. */
  filtered?: boolean;
  compact?: boolean;
  table?: (filtered: boolean) => ExportTable;
}) {
  const origin = useRef<Element | null>(null);
  const mark = (e: { currentTarget: Element }) => {
    origin.current = e.currentTarget;
  };
  const run = (f: Format, shown: boolean) => {
    const t = table ? table(shown) : scrapeTable(origin.current);
    download(f, t, subject, `${cap(subject)} ${formatIsoDate(new Date())}`);
  };
  const items = (shown: boolean, scope?: string) =>
    FORMATS[kind].map((f) => (
      <MenuItem
        key={`${shown}${f.key}`}
        aria-label={scope ? m.kit_export_scoped_format({ format: f.label, scope }) : undefined}
        onSelect={() => run(f, shown)}
      >
        <span className="flex-1">{f.label}</span>
        <span className="text-xs text-faint-foreground">{f.ext}</span>
      </MenuItem>
    ));
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button
          variant={compact ? "ghost" : "secondary"}
          size={compact ? "xs" : "sm"}
          onPointerDown={mark}
          onKeyDown={mark}
        >
          <ArrowDownTrayIcon />
          {label}
          <ChevronDownIcon className="-mr-1 text-faint-foreground" />
        </Button>
      </MenuTrigger>
      <MenuContent
        align="end"
        className="max-w-(--radix-dropdown-menu-content-available-width) min-w-[min(14rem,var(--radix-dropdown-menu-content-available-width))]"
      >
        {kind === "data" && filtered ? (
          <>
            <MenuLabel>{m.kit_export_view()}</MenuLabel>
            {items(true, m.kit_export_view())}
            <MenuSeparator />
            <MenuLabel>{m.kit_export_all()}</MenuLabel>
            {items(false, m.kit_export_all())}
          </>
        ) : (
          <>
            <MenuLabel>
              {kind === "data" ? m.kit_export_data_formats() : m.kit_export_document_formats()}
            </MenuLabel>
            {items(false)}
          </>
        )}
      </MenuContent>
    </Menu>
  );
}
