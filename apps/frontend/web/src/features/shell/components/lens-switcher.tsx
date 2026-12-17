import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Menu,
  MenuContent,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { EyeIcon } from "@phosphor-icons/react";
import { parseAsString, useQueryState } from "nuqs";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import { lensLabel } from "../model/catalogue";
import { pageLens } from "../model/page-lens";
import { ChevronUpDownMini } from "./heroicons";

/**
 * The lens switcher (spec 0031 FR-007): shown only when the person has more than one lens on the page in view
 * (Kelola, Pantau, Kelas, Pribadi). The lens is kept in the URL (?lens=), so a shared link opens the same view.
 */
export function LensSwitcher() {
  const { navigation, context } = useShell();
  const route = useCurrentRoute();
  const [requested, setRequested] = useQueryState("lens", parseAsString);
  const item = navigation
    ?.flatMap((s) => s.groups.flatMap((g) => g.items))
    .find((i) => i.route === route);
  if (!item || !context || item.lenses.length < 2) return null;
  const lens = pageLens(requested, item.lenses, context.access);
  if (!lens) return null;

  return (
    <Menu>
      <MenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          // A phone has no room for the label beside the workspace, so the lens shows as an eye there.
          className="min-w-0 shrink max-sm:shrink-0 max-sm:px-2.5"
          aria-label={m.shell_lens_current({ lens: lensLabel[lens]() })}
        >
          <EyeIcon aria-hidden className="size-4 sm:hidden" />
          <span className="truncate max-sm:sr-only">{lensLabel[lens]()}</span>
          <ChevronUpDownMini className="max-sm:hidden" />
        </Button>
      </MenuTrigger>
      <MenuContent className="w-56 max-w-(--radix-dropdown-menu-content-available-width) min-w-0">
        <MenuLabel>{m.shell_lens()}</MenuLabel>
        <MenuRadioGroup value={lens} onValueChange={(next) => void setRequested(next)}>
          {item.lenses.map((l) => (
            <MenuRadioItem key={l} value={l}>
              {lensLabel[l]()}
            </MenuRadioItem>
          ))}
        </MenuRadioGroup>
      </MenuContent>
    </Menu>
  );
}
