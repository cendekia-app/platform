import type { LibraryCopy } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { useMemo } from "react";

import { PrintJob } from "~/components/documents/paper";
import { useLetterhead } from "~/hooks/use-letterhead";
import { qrPath } from "~/lib/qr-path";

import { labelSheets } from "../model/book";

/** The code of a copy as a QR code beside its place on the shelf. */
function Label({ code, callNumber, school }: { code: string; callNumber: string; school: string }) {
  const { size, path } = useMemo(() => qrPath(code), [code]);
  return (
    <section className="doc-label">
      <svg
        viewBox={`0 0 ${size} ${size}`}
        className="doc-label-qr shrink-0"
        shapeRendering="crispEdges"
        role="img"
        aria-label={m.lib_label_qr({ code })}
      >
        <path d={path} fill="currentColor" />
      </svg>
      <div className="min-w-0 flex-1">
        <p className="doc-card-kind line-clamp-2">{school}</p>
        <p className="doc-card-name line-clamp-4 wrap-anywhere whitespace-pre-line">
          {/* One part to a line, as on the spine of a book. */}
          {callNumber.replaceAll(" ", "\n")}
        </p>
        <p className="doc-card-number">{code}</p>
      </div>
    </section>
  );
}

/** Prints the labels of copies, twenty-four to an A4 sheet. */
export function LabelsPrint({
  unit,
  copies,
  callNumber,
  onDone,
}: {
  unit: string;
  copies: readonly LibraryCopy[];
  callNumber: string;
  onDone: () => void;
}) {
  const school = useLetterhead(unit);
  // The printer starts as soon as the sheets are there. They go out without a name when it cannot be read.
  if (school.isPending) return null;
  return (
    <PrintJob onDone={onDone}>
      {labelSheets(copies).map((sheet) => (
        <article key={sheet[0]?.id} className="doc-sheet doc-a4-labels doc-font-arial">
          {sheet.map(({ id, code }) => (
            <Label key={id} {...{ code, callNumber }} school={school.data?.name ?? ""} />
          ))}
        </article>
      ))}
    </PrintJob>
  );
}
