import { m } from "@cendekia/i18n/messages";
import {
  Menu,
  MenuContent,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { BankIcon, BuildingsIcon, CaretUpDownIcon, type Icon } from "@phosphor-icons/react";

import { useShell } from "../hooks/use-shell";

/** The radio value of the foundation overview; every unit uses its id. */
const overview = "";

/**
 * The workspace scope at the top left (spec 0031 FR-008): the yayasan, then the lembaga in use. Someone who may open
 * more than one picks the foundation overview or a unit from the menu; the switch happens in place.
 */
export function WorkspaceSwitcher() {
  const { workspace, scope, switchTo } = useShell();
  if (!workspace || !scope) return null;
  const { foundation } = workspace;
  const choices = [
    ...(workspace.acrossUnits && foundation ? [{ id: overview, name: m.shell_all_units() }] : []),
    ...workspace.units,
  ];
  const current = scope.kind === "unit" ? scope.unit.id : overview;
  const name = choices.find((c) => c.id === current)?.name ?? "";
  const label = (
    <>
      <Tile icon={current === overview ? BankIcon : BuildingsIcon} />
      <span className="truncate font-medium">{name}</span>
    </>
  );

  return (
    <nav aria-label={m.shell_workspace()} className="flex min-w-0 items-center text-sm">
      {foundation && (
        <span className="hidden min-w-0 items-center gap-1 text-muted-foreground md:flex">
          <span className="max-w-60 truncate px-1.5">{foundation}</span>
          <span aria-hidden className="text-lg font-light text-faint-foreground">
            /
          </span>
        </span>
      )}
      {choices.length < 2 ? (
        <span className="flex h-8 min-w-0 items-center gap-2 px-1.5">{label}</span>
      ) : (
        <Menu>
          <MenuTrigger asChild>
            <button
              type="button"
              aria-label={m.shell_pick_unit_current({ unit: name })}
              className="group flex h-8 min-w-0 items-center gap-2 rounded-sm px-1.5 transition-control outline-none hover:bg-canvas-hover focus-visible:outline-2 focus-visible:outline-ring data-[state=open]:bg-canvas-hover"
            >
              {label}
              <CaretUpDownIcon className="size-3.5 shrink-0 text-faint-foreground" aria-hidden />
            </button>
          </MenuTrigger>
          <MenuContent className="w-72">
            {foundation && <MenuLabel>{m.shell_units_of({ foundation })}</MenuLabel>}
            <MenuRadioGroup value={current} onValueChange={(id) => void switchTo(id || null)}>
              {choices.map((choice) => (
                <MenuRadioItem key={choice.id} value={choice.id}>
                  <span className="truncate">{choice.name}</span>
                </MenuRadioItem>
              ))}
            </MenuRadioGroup>
          </MenuContent>
        </Menu>
      )}
    </nav>
  );
}

/** A neutral raised tile for the foundation or a unit; DESIGN.md keeps icon tiles uncoloured. */
function Tile({ icon: Glyph }: { icon: Icon }) {
  return (
    <span className="grid size-6 shrink-0 place-items-center rounded-xs bg-card text-foreground shadow-raised">
      <Glyph className="size-3.5" aria-hidden />
    </span>
  );
}
