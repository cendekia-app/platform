import { m } from "@cendekia/i18n/messages";
import {
  Menu,
  MenuContent,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { cn } from "@cendekia/ui/lib/utils";
import { type ReactNode, useId } from "react";

import { useShell } from "../hooks/use-shell";
import type { WorkspaceUnit } from "../model/shell-repository";
import { foundationShort } from "../model/workspace-scope";
import { FactTags } from "./fact-tags";
import {
  AcademicCapOutline,
  BuildingLibraryOutline,
  CheckMini,
  ChevronUpDownMini,
  type Glyph,
  Squares2X2Micro,
} from "./heroicons";

/** The radio value of the foundation overview; every unit uses its id. */
const overview = "";

const trigger =
  "group flex h-8 min-w-0 items-center gap-2 rounded-md px-1.5 text-sm outline-none transition-colors hover:bg-canvas-hover focus-visible:outline-2 focus-visible:outline-ring data-[state=open]:bg-canvas-hover";

/** Choice rows: a tile on the left and the check on the right, as in the prototype; the radio dot is not drawn. */
const choiceRow = "h-auto gap-2 py-1.5 pl-2 pointer-fine:h-auto [&>span:first-child]:hidden";

/**
 * The workspace as one line in the top bar (spec 0031 FR-008): yayasan / lembaga. Someone who acts across units
 * opens the foundation overview from the yayasan and picks a unit from the lembaga's menu; the switch happens in
 * place. Anyone else reads the yayasan as a plain label and sees only their own unit.
 */
export function WorkspaceSwitcher() {
  const { workspace, scope, switchTo } = useShell();
  if (!workspace || !scope) return null;
  const { foundation, units, acrossUnits } = workspace;
  const current = scope.kind === "unit" ? scope.unit.id : overview;
  const atOverview = current === overview;
  const unit = scope.kind === "unit" ? scope.unit : null;
  const pick = (id: string) => void switchTo(id || null);

  const unitName = unit ? currentUnitLabel(unit) : m.shell_all_units();
  const unitLabel = (
    <>
      <span className="flex shrink-0 max-sm:hidden">
        <OrgTile icon={unit ? AcademicCapOutline : Squares2X2Micro} size="xs" />
      </span>
      <span className="truncate font-medium">{unitName}</span>
    </>
  );

  // The overview belongs to a foundation, so without one the menu lists the units alone.
  const withOverview = !!foundation && acrossUnits;
  return (
    <nav aria-label={m.shell_workspace()} className="flex min-w-8 items-center">
      {foundation && (
        <FoundationCrumb
          name={foundation}
          switchable={acrossUnits}
          current={atOverview}
          onOpen={() => pick(overview)}
        />
      )}

      {units.length + (withOverview ? 1 : 0) < 2 ? (
        <span className="flex h-8 min-w-0 items-center gap-2 px-1.5 text-sm">{unitLabel}</span>
      ) : (
        <UnitMenu
          label={unitLabel}
          unitName={unitName}
          short={foundation ? foundationShort(foundation) : null}
          units={units}
          withOverview={withOverview}
          current={current}
          onPick={pick}
        />
      )}
    </nav>
  );
}

/** The adapter supplies a display label. Keep an existing level prefix rather than showing it twice. */
function currentUnitLabel({ name, level }: WorkspaceUnit) {
  const label = level?.trim();
  if (!label) return name;
  const prefix = label.toLowerCase();
  const lowerName = name.trimStart().toLowerCase();
  const rest = lowerName.slice(prefix.length);
  if (lowerName.startsWith(prefix) && (!rest || /^[\s\p{P}]/u.test(rest))) return name;
  return `${label} ${name}`;
}

/** The yayasan and the slash that leads to its lembaga. */
function FoundationCrumb(props: {
  name: string;
  switchable: boolean;
  current: boolean;
  onOpen: () => void;
}) {
  // A phone shows the lembaga alone; the yayasan overview stays in the lembaga menu.
  return (
    <span className="flex min-w-0 items-center max-sm:hidden">
      <FoundationChip {...props} short={foundationShort(props.name)} />
      <span
        className="hidden px-0.5 text-lg font-light text-faint-foreground sm:block lg:hidden xl:block"
        aria-hidden
      >
        /
      </span>
    </span>
  );
}

/** The lembaga in use, opening a menu of the overview (for someone who acts across units) and every unit. */
function UnitMenu(props: {
  label: ReactNode;
  unitName: string;
  /** The foundation's short name, or null when the units belong to none. */
  short: string | null;
  units: readonly WorkspaceUnit[];
  withOverview: boolean;
  current: string;
  onPick: (id: string) => void;
}) {
  const { label, unitName, short, units, withOverview, current, onPick } = props;
  return (
    <Menu>
      <MenuTrigger asChild>
        <button
          type="button"
          className={trigger}
          aria-label={m.shell_pick_unit_current({ unit: unitName })}
        >
          {label}
          <ChevronUpDownMini className="size-3.5 shrink-0 text-faint-foreground group-hover:text-muted-foreground" />
        </button>
      </MenuTrigger>
      <MenuContent className="w-72">
        <MenuLabel>{short ? m.shell_units_of({ foundation: short }) : m.shell_units()}</MenuLabel>
        <MenuRadioGroup value={current} onValueChange={onPick}>
          {withOverview && (
            <MenuRadioItem value={overview} className={choiceRow}>
              <OrgTile icon={Squares2X2Micro} size="md" />
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{m.shell_all_units()}</span>
                <span className="block truncate text-xs text-muted-foreground">
                  {m.shell_foundation_summary()}
                </span>
              </span>
              {current === overview && <CheckMini className="size-4" />}
            </MenuRadioItem>
          )}
          {units.map((u) => (
            <UnitChoice key={u.id} unit={u} chosen={u.id === current} />
          ))}
        </MenuRadioGroup>
      </MenuContent>
    </Menu>
  );
}

/**
 * One unit to switch to, named by the unit alone; its level and pupil count describe it, so a screen reader reads
 * "SD Bina Bangsa" first and the facts after.
 */
function UnitChoice({ unit, chosen }: { unit: WorkspaceUnit; chosen: boolean }) {
  const id = useId();
  const students =
    unit.students === undefined ? undefined : m.shell_student_count({ count: unit.students });
  return (
    <MenuRadioItem
      value={unit.id}
      className={choiceRow}
      aria-labelledby={`${id}-name`}
      aria-describedby={`${id}-facts`}
    >
      <OrgTile icon={AcademicCapOutline} size="md" />
      <span className="min-w-0 flex-1">
        <span id={`${id}-name`} className="block truncate font-medium">
          {unit.name}
        </span>
        <span id={`${id}-facts`} className="block">
          <FactTags items={[unit.level, students]} />
        </span>
      </span>
      {chosen && <CheckMini className="size-4" />}
    </MenuRadioItem>
  );
}

/** The yayasan: a way to its overview for someone who acts across units, otherwise a plain label. */
function FoundationChip(props: {
  name: string;
  short: string;
  switchable: boolean;
  current: boolean;
  onOpen: () => void;
}) {
  const { name, short, switchable, current, onOpen } = props;
  return switchable ? (
    <button
      type="button"
      onClick={onOpen}
      aria-current={current ? "page" : undefined}
      aria-label={m.shell_summary_of({ foundation: name })}
      className={cn(
        trigger,
        "hidden sm:flex lg:hidden xl:flex",
        !current && "text-muted-foreground",
      )}
    >
      <OrgTile icon={BuildingLibraryOutline} size="xs" />
      <span className="truncate font-medium">{short}</span>
    </button>
  ) : (
    <span className="hidden h-8 min-w-0 items-center gap-2 px-1.5 text-sm text-muted-foreground sm:flex">
      <OrgTile icon={BuildingLibraryOutline} size="xs" />
      <span className="truncate">{short}</span>
    </span>
  );
}

/** The foundation or unit mark until the school uploads its logo: a raised white tile with a neutral glyph. */
function OrgTile({ icon: Glyph, size }: { icon: Glyph; size: "xs" | "md" }) {
  return (
    <span
      aria-hidden
      className={cn(
        "inline-grid shrink-0 place-items-center bg-card text-foreground shadow-raised",
        size === "xs" ? "size-5 rounded-md" : "size-8 rounded-lg",
      )}
    >
      <Glyph className={size === "xs" ? "size-3" : "size-4"} />
    </span>
  );
}
