import { cn } from "@cendekia/ui/lib/utils";
import type { CSSProperties, ReactNode } from "react";

import { DEFAULT_SCHOOL_PROFILE, type SchoolProfile } from "~/components/print/school-profile";

import type { DocLayout } from "./model";

export type Orientation = "portrait" | "landscape";

/** One sheet. `watermark` marks a draft so a printed draft cannot pass for the signed document. */
export function Sheet({
  layout,
  orientation = "portrait",
  watermark,
  school = DEFAULT_SCHOOL_PROFILE,
  children,
}: {
  layout: DocLayout;
  orientation?: Orientation;
  watermark?: string;
  school?: SchoolProfile;
  children: ReactNode;
}) {
  return (
    <div
      style={{ "--doc-accent": school.accent } as CSSProperties}
      className={cn(
        "doc-sheet",
        orientation === "landscape"
          ? "doc-a4-landscape"
          : layout.paper === "f4"
            ? "doc-f4"
            : "doc-a4",
        layout.font === "arial"
          ? "doc-font-arial"
          : layout.font === "bookman"
            ? "doc-font-bookman"
            : "doc-font-times",
      )}
    >
      {watermark && (
        <span aria-hidden className="doc-watermark absolute inset-0 grid place-items-center">
          {watermark}
        </span>
      )}
      {children}
    </div>
  );
}

function Seal({ school }: { school: SchoolProfile }) {
  const initials =
    school.short
      .replace(/['’]/g, "")
      .split(/\s+/)
      .slice(1)
      .map((w) => w[0] ?? "")
      .join("")
      .slice(0, 3) || school.short.slice(0, 2);
  return (
    <span aria-hidden className="doc-seal grid shrink-0 place-items-center rounded-full font-bold">
      {initials.toUpperCase()}
    </span>
  );
}

/** Kop surat from school profile: foundation, school, accreditation and IDs, address, double rule. */
export function Letterhead({ school = DEFAULT_SCHOOL_PROFILE }: { school?: SchoolProfile }) {
  return (
    <header className="doc-kop-rule mb-5 flex items-center gap-4 pb-2.5">
      <Seal school={school} />
      <div className="min-w-0 flex-1 text-center">
        {school.foundation && school.foundation !== school.name && (
          <p className="doc-text-kop-sub uppercase">{school.foundation}</p>
        )}
        <p className="doc-text-kop doc-accent uppercase">{school.name}</p>
        <p className="doc-text-small">
          {school.accreditation} · {school.ids.map((i) => `${i.label} ${i.value}`).join(" · ")}
        </p>
        <p className="doc-text-tiny">{school.address}</p>
        <p className="doc-text-tiny">
          Telp. {school.phone} · {school.email} · {school.web}
        </p>
      </div>
      <span aria-hidden className="doc-seal shrink-0 opacity-0" />
    </header>
  );
}

/** A centred, underlined title with its number under it (SK, keterangan, berita acara). */
export function DocTitle({
  title,
  number,
  sub,
}: {
  title: string;
  number?: ReactNode;
  sub?: ReactNode;
}) {
  return (
    <div className="mb-5 text-center">
      <p className="doc-text-title uppercase underline underline-offset-4">{title}</p>
      {number !== undefined && <p>Nomor: {number}</p>}
      {sub && <p className="mt-1">{sub}</p>}
    </div>
  );
}

/** Nomor, lampiran and perihal on the left, place and date on the right: head of an official letter. */
export function LetterHead({
  number,
  attach,
  subject,
  date,
  city = DEFAULT_SCHOOL_PROFILE.city,
}: {
  number: ReactNode;
  attach?: string;
  subject: string;
  date: string;
  city?: string;
}) {
  return (
    <div className="mb-5 flex items-start gap-6">
      <Facts
        rows={[
          ["Nomor", number],
          ["Lampiran", attach || "-"],
          ["Perihal", <strong key="s">{subject}</strong>],
        ]}
        tight
      />
      <p className="ml-auto shrink-0">
        {city}, {date}
      </p>
    </div>
  );
}

/** Label, colon, value rows, the way Indonesian forms list a person's details. */
export function Facts({
  rows,
  tight,
  className,
}: {
  rows: [string, ReactNode][];
  tight?: boolean;
  className?: string;
}) {
  return (
    <table className={cn("border-collapse", !tight && "my-3 ml-8", className)}>
      <tbody>
        {rows.map(([k, v], i) => (
          // oxlint-disable-next-line react/no-array-index-key -- label may repeat in custom blocks
          <tr key={`${k}-${i}`} className="align-top">
            <td className={cn("pr-2", !tight && "doc-label-col")}>{k}</td>
            <td className="pr-2">:</td>
            <td>{v || "-"}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export function Para({
  children,
  indent = true,
  className,
}: {
  children: ReactNode;
  indent?: boolean;
  className?: string;
}) {
  return <p className={cn("mb-3 text-justify", indent && "indent-12", className)}>{children}</p>;
}

/** A numbered list from text typed one item per line. */
export function Lines({ text, className }: { text: string; className?: string }) {
  const items = text
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);
  if (!items.length) return null;
  return (
    <ol className={cn("mb-3 ml-14 list-decimal", className)}>
      {items.map((l, i) => (
        // oxlint-disable-next-line react/no-array-index-key -- duplicate line text allowed
        <li key={i}>{l}</li>
      ))}
    </ol>
  );
}

const EMPTY_RIGHT: number[] = [];

/** A ruled table with a header row. `right` aligns those column indexes right (money, scores). */
export function DocTable({
  head,
  rows,
  right = EMPTY_RIGHT,
  foot,
}: {
  head: string[];
  rows: ReactNode[][];
  right?: number[];
  foot?: ReactNode[];
}) {
  return (
    <table className="doc-rule doc-text-small my-3 w-full border-collapse border">
      <thead>
        <tr>
          {head.map((h, i) => (
            <th
              // oxlint-disable-next-line react/no-array-index-key -- column label may repeat
              key={`${h}-${i}`}
              className={cn(
                "doc-rule border px-2 py-1 font-bold",
                right.includes(i) ? "text-right" : "text-left",
              )}
            >
              {h}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r, ri) => (
          // oxlint-disable-next-line react/no-array-index-key -- tabular printout rows
          <tr key={ri} className="align-top">
            {r.map((c, ci) => (
              <td
                // oxlint-disable-next-line react/no-array-index-key -- tabular printout cells
                key={ci}
                className={cn(
                  "doc-rule border px-2 py-1",
                  right.includes(ci) && "text-right tabular-nums",
                )}
              >
                {c}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
      {foot && (
        <tfoot>
          <tr>
            {foot.map((c, ci) => (
              <td
                // oxlint-disable-next-line react/no-array-index-key -- footer cells
                key={ci}
                className={cn(
                  "doc-rule border px-2 py-1 font-bold",
                  right.includes(ci) && "text-right tabular-nums",
                )}
              >
                {c}
              </td>
            ))}
          </tr>
        </tfoot>
      )}
    </table>
  );
}

export type Signer = { role: string; name: string; id?: string };

/** Signature blocks, side by side when there are two. */
export function Signatures({
  signers,
  date,
  place = DEFAULT_SCHOOL_PROFILE.city,
  verified,
  code,
}: {
  signers: Signer[];
  date?: string;
  place?: string;
  verified?: boolean;
  code?: string;
}) {
  return (
    <div
      className={cn(
        "mt-8 flex break-inside-avoid gap-8",
        signers.length > 1 ? "justify-between" : "justify-end",
      )}
    >
      {signers.map((s, i) => (
        <div key={`${s.role}-${s.name}`} className="min-w-56 text-left">
          {i === signers.length - 1 && date ? (
            <p>
              {place}, {date}
            </p>
          ) : (
            <p aria-hidden className="invisible">
              -
            </p>
          )}
          <p>{s.role}</p>
          {verified && i === signers.length - 1 ? (
            <div className="doc-sign-space doc-rule-soft doc-text-tiny my-1 flex flex-col justify-center rounded-sm border border-dashed px-2">
              <span className="font-bold">Ditandatangani secara elektronik</span>
              <span>Kode verifikasi {code}</span>
            </div>
          ) : (
            <div className="doc-sign-space" />
          )}
          <p className="font-bold underline underline-offset-2">{s.name}</p>
          {s.id && <p>{s.id}</p>}
        </div>
      ))}
    </div>
  );
}

/** Tembusan, one recipient per line, closing the letter. */
export function Copies({ text }: { text: string }) {
  const items = text
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);
  if (!items.length) return null;
  return (
    <div className="doc-text-small mt-8">
      <p className="underline">Tembusan:</p>
      <ol className="ml-5 list-decimal">
        {items.map((l, i) => (
          // oxlint-disable-next-line react/no-array-index-key -- duplicate recipient lines allowed
          <li key={i}>{l}</li>
        ))}
      </ol>
    </div>
  );
}
