import { m } from "@cendekia/i18n/messages";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@heroicons/react/16/solid";

import type { Handover } from "../model/class-savings-repository";
export function EnvelopeTrail({ today, count }: { today: Handover; count: number }) {
  const trail = [
    { label: m.cs_recorded(), meta: m.cs_recorded_at({ count }), done: true },
    { label: m.cs_sent(), meta: m.cs_envelope() + " " + today.id + " · " + today.at, done: true },
    { label: m.cs_counted(), meta: m.cs_deadline(), done: today.posted, current: !today.posted },
    { label: m.cs_credited(), meta: m.cs_automatic(), done: today.posted },
  ];
  return (
    <ol className="flex flex-col">
      {trail.map((t, i) => (
        <li
          aria-current={t.current ? "step" : undefined}
          key={t.label}
          className="relative flex gap-3 pb-5 last:pb-0"
        >
          {i < trail.length - 1 && (
            <span
              className={cn(
                "absolute top-6 -bottom-0 left-2.5 w-px",
                t.done ? "bg-primary" : "bg-border-strong",
              )}
            />
          )}
          <span
            className={cn(
              "relative grid size-5 shrink-0 place-items-center rounded-full",
              t.done
                ? "bg-primary text-primary-foreground"
                : t.current
                  ? "bg-card shadow-ring"
                  : "bg-card shadow-control",
            )}
          >
            {t.done ? (
              <CheckIcon className="size-3" />
            ) : (
              t.current && <span className="size-1.5 rounded-full bg-primary" />
            )}
          </span>
          <div className="-mt-0.5 min-w-0">
            <div
              className={cn(
                "text-sm font-medium",
                !t.done && !t.current && "text-muted-foreground",
              )}
            >
              {t.label}
              <span className="sr-only"> {t.done ? m.cs_complete() : m.cs_waiting()}</span>
            </div>
            <div className="text-xs text-muted-foreground">
              <Facts>{t.meta}</Facts>
            </div>
          </div>
        </li>
      ))}
    </ol>
  );
}
