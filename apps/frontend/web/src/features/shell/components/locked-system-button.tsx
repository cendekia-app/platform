import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { useId, useState } from "react";
import { toast } from "sonner";

import { useShell } from "../hooks/use-shell";
import { systems } from "../model/catalogue";
import type { LockedSystem, LockReason } from "../model/locked-systems";
import { titleCase } from "../model/title-case";
import { KeyMini, LockClosedMini, SparklesMini } from "./heroicons";

const reasonText: Record<LockReason, () => string> = {
  unbought: m.shell_locked_unbought,
  role: m.shell_locked_role,
};

/** The most module names the card lists before it sums up the rest. */
const shownModules = 6;

/**
 * A system the person cannot open: a dimmed glyph with a small lock, the reason on hover and a short card on click
 * that names its modules and, where an adapter can deliver it, sends a proposal or an access request.
 */
export function LockedSystemButton({ lock }: { lock: LockedSystem }) {
  const { requestSystem } = useShell();
  const titleId = useId();
  const reasonId = useId();
  const [sending, setSending] = useState(false);
  const system = systems.find((s) => s.key === lock.key);
  if (!system) return null;
  const label = titleCase(system.label());
  const reason = reasonText[lock.reason]();
  const Glyph = system.icon;
  const unbought = lock.reason === "unbought";

  const send = async () => {
    if (!requestSystem) return;
    setSending(true);
    try {
      await requestSystem(lock.key, lock.reason);
      if (unbought) toast.success(m.shell_proposed(), { description: m.shell_proposed_detail() });
      else
        toast.success(m.shell_access_requested(), {
          description: m.shell_access_requested_detail(),
        });
    } catch {
      toast.error(m.shell_request_failed());
    } finally {
      setSending(false);
    }
  };

  return (
    <Popover>
      <Tooltip side="right" content={label} detail={reason}>
        <PopoverTrigger asChild>
          <button
            type="button"
            aria-label={m.shell_locked({ system: label, reason })}
            className="group relative grid size-9 shrink-0 place-items-center rounded-lg transition-colors duration-200 outline-none hover:bg-canvas-hover focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Glyph
              aria-hidden
              weight="regular"
              className="relative size-5 text-faint-foreground/55 transition-colors group-hover:text-faint-foreground"
            />
            <span
              aria-hidden
              className="absolute right-1 bottom-1 grid size-4 place-items-center rounded-full bg-canvas text-faint-foreground ring-1 ring-border"
            >
              <LockClosedMini className="size-2.5" />
            </span>
          </button>
        </PopoverTrigger>
      </Tooltip>
      <PopoverContent
        side="right"
        align="start"
        aria-labelledby={titleId}
        aria-describedby={reasonId}
        className="w-72 p-0"
      >
        <div className="flex w-full flex-col gap-3 p-4">
          <div className="flex items-center gap-3">
            <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-subtle text-muted-foreground">
              <Glyph weight="duotone" className="size-5" aria-hidden />
            </span>
            <div className="min-w-0">
              <p id={titleId} className="truncate text-sm font-semibold">
                {label}
              </p>
              <p id={reasonId} className="flex items-center gap-1 text-xs text-muted-foreground">
                <LockClosedMini className="size-3" />
                {reason}
              </p>
            </div>
          </div>
          {lock.modules.length > 0 && (
            <ul className="flex flex-wrap gap-1">
              {lock.modules.slice(0, shownModules).map((name) => (
                <li
                  key={name()}
                  className="rounded-xs bg-muted px-1.5 py-0.5 text-xs text-muted-foreground"
                >
                  {name()}
                </li>
              ))}
              {lock.modules.length > shownModules && (
                <li className="rounded-xs bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                  +{lock.modules.length - shownModules}
                </li>
              )}
            </ul>
          )}
          {requestSystem && (
            <Button
              size="sm"
              variant={unbought ? "primary" : "secondary"}
              loading={sending}
              onClick={() => void send()}
            >
              {unbought ? <SparklesMini /> : <KeyMini />}
              {unbought ? m.shell_propose() : m.shell_request_access()}
            </Button>
          )}
        </div>
      </PopoverContent>
    </Popover>
  );
}
