import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon } from "@phosphor-icons/react";

import { Window } from "~/components/forms/answer-parts";

type Row = { number: number; title: string; agreed?: string | undefined; read: () => void };

/** The statements of a school: which one the guardian agreed to, and the words behind it. */
export function StatementList({ rows, className }: { rows: readonly Row[]; className?: string }) {
  return (
    <ul aria-label={m.adm_statements()} className={cn("flex flex-col divide-y text-sm", className)}>
      {rows.map(({ number, title, agreed, read }) => (
        <li key={number} className="flex min-h-14 items-center gap-3 py-2">
          <div className="min-w-0 flex-1">
            <p className="font-medium wrap-anywhere">{title}</p>
            <p className="flex items-center gap-1 text-muted-foreground">
              {agreed && (
                <CheckCircleIcon weight="fill" aria-hidden className="shrink-0 text-success" />
              )}
              {agreed ?? m.adm_statement_not_agreed()}
            </p>
          </div>
          <Button
            size="sm"
            aria-label={m.bio_action_of({ action: m.apply_statement_read(), part: title })}
            onClick={read}
          >
            {m.apply_statement_read()}
          </Button>
        </li>
      ))}
    </ul>
  );
}

export const StatementText = ({ children }: { children: string }) => (
  <p className="text-sm wrap-anywhere whitespace-pre-line">{children}</p>
);

export function StatementWindow({
  title,
  text,
  onClose,
}: {
  title: string;
  text: string;
  onClose: () => void;
}) {
  return (
    <Window title={title} close={onClose}>
      <StatementText>{text}</StatementText>
    </Window>
  );
}
