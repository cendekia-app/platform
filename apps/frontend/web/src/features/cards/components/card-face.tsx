import type { UnitProfile } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { useMemo } from "react";

import { PrintJob } from "~/components/documents/paper";
import { printedCode } from "~/lib/card-code";
import { qrPath } from "~/lib/qr-path";

import { sheetsOf, type HolderKind } from "../model/card";

export type Printed = { code: string; kind: HolderKind; name: string; number?: string };

/** One card at its real size, 85.6 by 54 mm. It names no class, so it lasts until the holder leaves. */
function CardFace({ card, school }: { card: Printed; school: UnitProfile }) {
  const { size, path } = useMemo(() => qrPath(printedCode(card.code)), [card.code]);
  const student = card.kind === "student";
  return (
    <section className="doc-card">
      <header className="doc-card-head">
        {school.logoUrl && <img src={school.logoUrl} alt="" className="doc-card-logo" />}
        <span className="min-w-0">
          <span className="doc-card-school line-clamp-2">{school.unit.name}</span>
          <span className="doc-card-kind block">
            {student ? m.card_face_student() : m.card_face_staff()}
          </span>
        </span>
      </header>
      <div className="flex min-h-0 flex-1 items-center gap-[4mm] px-[4mm]">
        <div className="min-w-0 flex-1">
          <p className="doc-card-name line-clamp-3 wrap-anywhere">{card.name}</p>
          {card.number && (
            <p className="doc-card-number">
              {`${student ? m.pupil_nis() : m.staff_nip()} ${card.number}`}
            </p>
          )}
        </div>
        <svg
          viewBox={`0 0 ${size} ${size}`}
          className="doc-card-qr shrink-0"
          shapeRendering="crispEdges"
          role="img"
          aria-label={m.card_face_qr({ name: card.name })}
        >
          <path d={path} fill="#000" />
        </svg>
      </div>
      <p className="doc-card-foot truncate">{m.card_face_found()}</p>
    </section>
  );
}

/** Prints ten cards to an A4 sheet. */
export function CardsPrint({
  cards,
  school,
  onDone,
}: {
  cards: readonly Printed[];
  school: UnitProfile;
  onDone: () => void;
}) {
  return (
    <PrintJob onDone={onDone}>
      {sheetsOf(cards).map((sheet) => (
        <article key={sheet[0]?.code} className="doc-sheet doc-a4-cards doc-font-arial">
          {sheet.map((card) => (
            <CardFace key={card.code} card={card} school={school} />
          ))}
        </article>
      ))}
    </PrintJob>
  );
}
