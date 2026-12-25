import type { CourseCertificate } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { Letterhead } from "~/components/documents/paper";
import { attendedText, certificateKinds } from "~/lib/course";
import { plainDay } from "~/lib/day-text";

const cell = "border doc-rule px-2 py-0.5";
/** Beyond this many materials the table runs in two columns, so the page stays one page. */
const oneColumn = 8;

/** One landscape page: who passed what, with every material and its score (Permendikdasmen 24/2025, article 44). */
export function CertificatePaper({ certificate }: { certificate: CourseCertificate }) {
  const { kind, number, learner, birthPlace, bornOn, programme, joined, issuedOn } = certificate;
  const { school, schoolNumber, address, accreditation, materials, principal } = certificate;
  const born = [birthPlace, bornOn && plainDay(bornOn)].filter(Boolean).join(", ");
  const half = materials.length > oneColumn ? Math.ceil(materials.length / 2) : materials.length;
  return (
    <article className="doc-sheet doc-a4-landscape doc-font-times wrap-anywhere">
      <Letterhead name={school} number={schoolNumber} address={address} />
      <div className="mt-3 text-center">
        <h2 className="doc-text-title uppercase">{certificateKinds[kind]()}</h2>
        <p>{m.crs_paper_number({ number })}</p>
        <p className="mt-3">{m.crs_paper_given()}</p>
        <p className="doc-text-name">{learner}</p>
        {born && <p>{m.crs_paper_born({ born })}</p>}
        <p className="mt-2">
          {kind === "competency"
            ? m.crs_paper_passed({ programme })
            : m.crs_paper_finished({ programme })}
        </p>
        <p>
          {m.crs_paper_period({
            from: plainDay(joined),
            to: plainDay(issuedOn),
            attended: attendedText(certificate),
          })}
        </p>
        {accreditation && <p>{m.crs_paper_accreditation({ number: accreditation })}</p>}
      </div>
      <div
        className={cn(
          "mt-3 grid items-start gap-6",
          half < materials.length ? "grid-cols-2" : "mx-auto w-2/3",
        )}
      >
        <Scores items={materials.slice(0, half)} from={1} />
        {half < materials.length && <Scores items={materials.slice(half)} from={half + 1} />}
      </div>
      <footer className="mt-4 ml-auto w-1/3 break-inside-avoid text-center">
        <p>{[certificate.signedAt, plainDay(issuedOn)].filter(Boolean).join(", ")}</p>
        <p>{m.crs_paper_principal()}</p>
        <div className="doc-sign-space" />
        <p className="font-bold">{principal || "\u00a0"}</p>
        {certificate.principalNumber && (
          <p>{m.crs_paper_principal_number({ number: certificate.principalNumber })}</p>
        )}
      </footer>
    </article>
  );
}

const Scores = ({ items, from }: { items: CourseCertificate["materials"]; from: number }) => (
  <table className="doc-text-small w-full border-collapse">
    <thead>
      <tr className="text-left">
        <th className={`${cell} w-12 whitespace-nowrap`}>{m.crs_paper_row()}</th>
        <th className={cell}>{m.crs_paper_material()}</th>
        <th className={`${cell} w-16 text-right`}>{m.crs_paper_score()}</th>
      </tr>
    </thead>
    <tbody>
      {items.map(({ name, score }, index) => (
        <tr key={name}>
          <td className={cell}>{formatNumber(from + index)}</td>
          <td className={cell}>{name}</td>
          <td className={`${cell} text-right`}>{formatNumber(score)}</td>
        </tr>
      ))}
    </tbody>
  </table>
);
