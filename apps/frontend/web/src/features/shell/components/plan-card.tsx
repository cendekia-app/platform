import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@cendekia/ui/components/dialog";
import { Progress } from "@cendekia/ui/components/progress";
import { cn } from "@cendekia/ui/lib/utils";
import { useId } from "react";

import { useShell } from "../hooks/use-shell";
import { systems } from "../model/catalogue";
import { isFamilyOnly } from "../model/home-navigation";
import { moduleOverview, type ModuleStanding } from "../model/module-overview";
import { titleCase } from "../model/title-case";
import { ArrowRightMini, BuildingLibraryOutline } from "./heroicons";

const standingLabel: Record<ModuleStanding, () => string> = {
  active: m.shell_module_active,
  trial: m.shell_module_trial,
  off: m.shell_module_off,
};

/**
 * The foundation's trial above the person, as in the prototype: the module on trial, its last day, how far along it
 * is, and "Lihat modul", which lists every module with where it stands for the unit. Hidden when nothing is on trial,
 * and from guardians, who never buy modules.
 */
export function PlanCard() {
  const { workspace, context } = useShell();
  const titleId = useId();
  const trial = workspace?.trial;
  const system = systems.find((s) => s.key === trial?.system);
  if (!trial || !system || isFamilyOnly(context?.access.roles ?? [])) return null;
  const until = new Date(`${trial.until}T00:00:00+07:00`);
  const rows = moduleOverview(context?.entitlements ?? [], trial.system);

  return (
    <div className="relative overflow-hidden rounded-xl bg-card p-3.5 shadow-card">
      <div className="flex items-center gap-3">
        <span
          aria-hidden
          className="grid size-10 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised"
        >
          <BuildingLibraryOutline className="size-5" />
        </span>
        <div className="min-w-0">
          <div id={titleId} className="text-sm font-semibold">
            {m.shell_trial_of({ module: trial.plan })}
          </div>
          <div className="text-xs text-muted-foreground tabular-nums">
            {m.shell_trial_until({ date: formatDate(until, { month: "short" }) })}
          </div>
        </div>
      </div>
      <Progress className="mt-3" value={trial.elapsed} size="sm" aria-labelledby={titleId} />
      <Dialog>
        <DialogTrigger asChild>
          <Button size="sm" variant="primary" className="mt-3 w-full">
            <ArrowRightMini />
            {m.shell_see_modules()}
          </Button>
        </DialogTrigger>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{m.shell_modules_title()}</DialogTitle>
            <DialogDescription>{m.shell_modules_description()}</DialogDescription>
          </DialogHeader>
          <DialogBody>
            <ul className="flex flex-col gap-1">
              {rows.map(({ key, standing }) => {
                const row = systems.find((s) => s.key === key);
                if (!row) return null;
                const Glyph = row.icon;
                return (
                  <li key={key} className="flex h-11 items-center gap-3 text-sm">
                    <span
                      aria-hidden
                      className={cn(
                        "grid size-8 shrink-0 place-items-center rounded-lg",
                        standing === "off"
                          ? "bg-muted text-faint-foreground"
                          : "bg-card text-foreground shadow-raised",
                      )}
                    >
                      <Glyph className="size-4" />
                    </span>
                    <span className="min-w-0 flex-1 truncate">{titleCase(row.label())}</span>
                    <span
                      className={cn(
                        "text-xs",
                        standing === "off" ? "text-faint-foreground" : "text-muted-foreground",
                      )}
                    >
                      {standingLabel[standing]()}
                    </span>
                  </li>
                );
              })}
            </ul>
          </DialogBody>
        </DialogContent>
      </Dialog>
    </div>
  );
}
