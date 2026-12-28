import type { ReactNode } from "react";

/** A frame with a shaded head. A tall one leaves room to write by hand. */
export const Box = ({
  title,
  tall,
  children,
}: {
  title: string;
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
export const Lines = ({ title, rows }: { title: string; rows: readonly [string, string][] }) => (
  <table>
    <thead>
      <tr>
        <th colSpan={2}>{title}</th>
      </tr>
    </thead>
    <tbody>
      {rows.map(([label, value]) => (
        <tr key={label}>
          <td>{label}</td>
          <td className="whitespace-nowrap">: {value}</td>
        </tr>
      ))}
    </tbody>
  </table>
);
