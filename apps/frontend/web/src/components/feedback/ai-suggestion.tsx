import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";
import { SparkleIcon } from "@phosphor-icons/react";
import { useState, type ReactNode } from "react";

type AiSuggestionProps = {
  title: ReactNode;
  /** What the suggestion read, said every time. */
  basis: ReactNode;
  body: ReactNode;
  points?: ReactNode[];
  acceptLabel: string;
  onAccept: () => void;
  onDismiss: () => void;
  extra?: ReactNode;
};

/**
 * A suggestion from the AI gateway. It names what it read, never acts by itself, and ends with a person choosing to
 * apply or dismiss it; once applied it stays as a one-line record.
 */
export function AiSuggestion({
  title,
  basis,
  body,
  points,
  acceptLabel,
  onAccept,
  onDismiss,
  extra,
}: AiSuggestionProps) {
  const [state, setState] = useState<"open" | "applied" | "dismissed">("open");
  if (state === "dismissed") return null;
  const header = (
    <CardHeader className="flex-row items-start gap-3">
      <SparkleIcon weight="fill" aria-hidden className="mt-0.5 size-5 shrink-0 ai-spark" />
      <span className="min-w-0 flex-1">
        <CardTitle className="text-base">{title}</CardTitle>
        <CardDescription>{basis}</CardDescription>
      </span>
      {state === "applied" && <Badge tone="success">{m.ai_suggestion_applied()}</Badge>}
    </CardHeader>
  );
  if (state === "applied") return <Card>{header}</Card>;
  return (
    <Card>
      {header}
      <CardContent className="flex flex-col gap-3">
        <div className="text-sm text-foreground">{body}</div>
        {points && (
          <ul className="flex flex-col gap-1.5 text-sm text-muted-foreground">
            {points.map((p, i) => (
              // The points are a fixed list read once; their order is their identity.
              // oxlint-disable-next-line react/no-array-index-key
              <li key={i} className="flex gap-2">
                <span
                  aria-hidden
                  className="mt-2 size-1 shrink-0 rounded-full bg-faint-foreground"
                />
                {p}
              </li>
            ))}
          </ul>
        )}
        {extra}
        <div className="flex flex-wrap items-center gap-2 pt-1">
          <Button
            variant="primary"
            onClick={() => {
              setState("applied");
              onAccept();
            }}
          >
            {acceptLabel}
          </Button>
          <Button
            variant="ghost"
            onClick={() => {
              setState("dismissed");
              onDismiss();
            }}
          >
            {m.ai_suggestion_dismiss()}
          </Button>
          <span className="text-xs text-faint-foreground">{m.ai_suggestion_note()}</span>
        </div>
      </CardContent>
    </Card>
  );
}
