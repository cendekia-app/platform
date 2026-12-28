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
  <li className="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-x-3 gap-y-1.5 py-2.5 text-sm">
    <div className="flex min-w-0 flex-col gap-0.5 sm:row-span-2">
      <span className="font-medium">{title}</span>
      {about && <span className="wrap-anywhere">{about}</span>}
      <span className="text-muted-foreground">{when}</span>
      {badges && <span className="mt-1 flex flex-wrap gap-1.5">{badges}</span>}
    </div>
    <span className="text-right font-medium tabular">{amount}</span>
    {/* Under the text on a phone, where beside it would leave no room to read. */}
    {action && <div className="col-span-2 sm:col-span-1 sm:justify-self-end">{action}</div>}
  </li>
);
