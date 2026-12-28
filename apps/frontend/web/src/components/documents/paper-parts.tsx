import { cn } from "@cendekia/ui/lib/utils";
import { Fragment, type ReactNode } from "react";

/** A bordered cell of a printed table. */
export const paperCell = "border doc-rule px-2 py-1 align-top";

/** Who and what a document is about: a name on the left, its value after a colon. */
export const PaperFacts = ({ rows }: { rows: readonly (readonly [string, ReactNode])[] }) => (
  <dl className="mt-4 mb-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3">
    {rows.map(([label, value]) => (
      <Fragment key={label}>
        <dt>{label}</dt>
        <dd>: {value}</dd>
      </Fragment>
    ))}
  </dl>
);

export const PaperTable = ({
  title,
  head,
  children,
}: {
  title?: string;
  /** A width makes a column narrow or wide; the others share what is left. */
  head: readonly (string | { label: string; width: string })[];
  children: ReactNode;
}) => (
  <section className="mt-4">
    {title && <h3 className="mb-1 break-after-avoid font-bold">{title}</h3>}
    <table className="w-full border-collapse">
      <thead>
        <tr className="text-left">
          {head.map((column) => {
            const { label, width } =
              typeof column === "string" ? { label: column, width: undefined } : column;
            return (
              <th key={label} className={cn(paperCell, width)}>
                {label}
              </th>
            );
          })}
        </tr>
      </thead>
      <tbody>{children}</tbody>
    </table>
  </section>
);

/** The line with place and day, the role, room for a signature, and the name under it. */
export const PaperSign = ({ on, role, name }: { on?: string; role: string; name?: string }) => (
  <div>
    {on !== undefined && <p>{on || "\u00a0"}</p>}
    <p>{role}</p>
    <div className="doc-sign-space" />
    <p className="doc-rule mx-auto w-4/5 border-b font-bold">{name || "\u00a0"}</p>
  </div>
);
