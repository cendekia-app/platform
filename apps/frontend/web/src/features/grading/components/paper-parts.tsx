import { createContext, type ReactNode, use } from "react";

/** Whether the sheet is printed in Indonesian and English (0067 FR-006). */
export const InEnglish = createContext(false);

type Message<T> = (values: T, options: { locale: "id" | "en" }) => string;

/** A fixed text of the sheet, with the English after it on a sheet in two languages. */
export function Text<T extends object = Record<string, never>>({
  of,
  with: values,
  beside,
}: {
  of: Message<T>;
  with?: T;
  /** Keeps the English on the same line. */
  beside?: boolean;
}) {
  const args = values ?? ({} as T);
  const english = use(InEnglish) && of(args, { locale: "en" });
  return (
    <>
      {of(args, { locale: "id" })}
      {english && (
        <>
          {" "}
          <span lang="en" className={`doc-english ${beside ? "" : "block"}`}>
            {english}
          </span>
        </>
      )}
    </>
  );
}

/** A frame with a shaded head. A tall one leaves room to write by hand. */
export const Box = ({
  title,
  tall,
  children,
}: {
  title: ReactNode;
  tall?: boolean;
  children?: ReactNode;
}) => (
  <table className="h-full break-inside-avoid">
    <thead>
      <tr>
        <th>{title}</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td className={`doc-report-text ${tall ? "h-20" : ""}`}>{children}</td>
      </tr>
    </tbody>
  </table>
);

/** A small table of names and values under one head. */
export const Lines = ({
  title,
  rows,
}: {
  title: ReactNode;
  rows: readonly { key: string; label: ReactNode; value: ReactNode }[];
}) => (
  <table>
    <thead>
      <tr>
        <th colSpan={2}>{title}</th>
      </tr>
    </thead>
    <tbody>
      {rows.map(({ key, label, value }) => (
        <tr key={key}>
          <td>{label}</td>
          <td className="whitespace-nowrap">: {value}</td>
        </tr>
      ))}
    </tbody>
  </table>
);
