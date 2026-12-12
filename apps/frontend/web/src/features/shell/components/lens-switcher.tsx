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
import { CaretUpDownIcon } from "@phosphor-icons/react";
import { useRouterState } from "@tanstack/react-router";
import { parseAsString, useQueryState } from "nuqs";

import { useShell } from "../hooks/use-shell";
import { lensLabel } from "../model/catalogue";
import { pageLens } from "../model/page-lens";

/**
 * The lens switcher (spec 0031 FR-007): shown only when the person has more than one lens on the page in view
 * (Kelola, Pantau, Kelas, Pribadi). The lens is kept in the URL (?lens=), so a shared link opens the same view.
 */
export function LensSwitcher() {
  const { navigation, context } = useShell();
  const route = useRouterState({ select: (s) => s.location.pathname });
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
          aria-label={m.shell_lens_current({ lens: lensLabel[lens]() })}
        >
          {lensLabel[lens]()}
          <CaretUpDownIcon aria-hidden />
        </Button>
      </MenuTrigger>
      <MenuContent>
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
