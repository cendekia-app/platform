import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";
import { CheckIcon } from "@heroicons/react/20/solid";
import { SparklesIcon } from "@heroicons/react/24/outline";
import { useState, type ReactNode } from "react";

/**
 * A suggestion from the AI gateway: names what it read, never acts by itself, and ends in a person
 * choosing to apply or dismiss it.
 */
export function AiSuggestion({
  title,
  basis,
  body,
  points,
  acceptLabel,
  acceptIcon,
  onAccept,
  onDismiss,
  extra,
}: {
  title: ReactNode;
  basis: ReactNode;
  body: ReactNode;
  points?: ReactNode[];
  acceptLabel: string;
  acceptIcon?: ReactNode;
  onAccept: () => void;
  onDismiss: () => void;
  extra?: ReactNode;
}) {
  const [state, setState] = useState<"open" | "applied" | "dismissed">("open");
  if (state === "dismissed") return null;

  const header = (
    <CardHeader className="flex-row items-start gap-3 space-y-0">
      <span
        aria-hidden
        className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary-soft text-primary-ink"
      >
        <SparklesIcon className="size-5" />
      </span>
      <div className="min-w-0 flex-1">
        <CardTitle className="text-base">{title}</CardTitle>
        <CardDescription>{basis}</CardDescription>
      </div>
      {state === "applied" && <Badge tone="success">Diterapkan</Badge>}
    </CardHeader>
  );

  if (state === "applied") {
    return <Card>{header}</Card>;
  }

  return (
    <Card>
      {header}
      <CardContent className="flex flex-col gap-3">
        <div className="text-sm text-foreground">{body}</div>
        {points && points.length > 0 && (
          <ul className="flex flex-col gap-1.5 text-sm text-muted-foreground">
            {points.map((point, index) => (
              // oxlint-disable-next-line react/no-array-index-key -- static suggestion bullet list
              <li key={index} className="flex gap-2">
                <span
                  aria-hidden
                  className="mt-2 size-1 shrink-0 rounded-full bg-faint-foreground"
                />
                <span>{point}</span>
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
            {acceptIcon ?? <CheckIcon aria-hidden />}
            {acceptLabel}
          </Button>
          <Button
            variant="ghost"
            onClick={() => {
              setState("dismissed");
              onDismiss();
            }}
          >
            Abaikan
          </Button>
          <span className="text-xs text-faint-foreground">
            Saran AI, keputusan tetap di tangan Anda.
          </span>
        </div>
      </CardContent>
    </Card>
  );
}
