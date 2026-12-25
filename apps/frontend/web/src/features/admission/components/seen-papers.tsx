import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { CheckIcon, MinusIcon } from "@phosphor-icons/react";

import { paperName } from "../model/intake";

/** Which originals the office saw. */
export function SeenPapers({
  papers,
  wave,
  row,
}: {
  papers: readonly IntakeDocumentsItem[];
  wave: Intake;
  row: Application;
}) {
  return (
    <ul className="divide-y rounded-lg border text-sm">
      {papers.map((key) => (
        <Paper
          key={key}
          name={paperName(key, wave.form?.ownPapers)}
          seen={row.seen.includes(key)}
        />
      ))}
    </ul>
  );
}

function Paper({ name, seen }: { name: string; seen: boolean }) {
  return (
    <li className="flex min-h-11 items-center justify-between gap-4 px-4 py-2.5">
      <span>{name}</span>
      <span
        className={
          seen
            ? "flex items-center gap-1.5 [&_svg]:text-success"
            : "flex items-center gap-1.5 text-warning-ink"
        }
      >
        {seen ? <CheckIcon aria-hidden /> : <MinusIcon aria-hidden />}
        {seen ? m.adm_seen() : m.adm_not_seen()}
      </span>
    </li>
  );
}
