import type { ReactNode } from "react";

/** One record as a line: what, about whom, when, who wrote it, how much, and what can be done with it. */
export const RecordRow = ({
  title,
  about,
  when,
  amount,
  badges,
  action,
}: {
  title: string;
  about?: string;
  /** The moment, with who wrote it down. */
  when: string;
  amount: ReactNode;
  badges?: ReactNode;
  action?: ReactNode;
}) => (
  <li className="flex items-start justify-between gap-3 py-2.5 text-sm">
    <div className="flex min-w-0 flex-col gap-0.5">
      <span className="font-medium">{title}</span>
      {about && <span className="wrap-anywhere">{about}</span>}
      <span className="text-muted-foreground">{when}</span>
      {badges && <span className="mt-1 flex flex-wrap gap-1.5">{badges}</span>}
    </div>
    <div className="flex shrink-0 flex-col items-end gap-1.5">
      <span className="font-medium tabular">{amount}</span>
      {action}
    </div>
  </li>
);
