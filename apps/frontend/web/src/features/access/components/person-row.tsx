import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { DotsThreeIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

export type PersonAction = {
  key: string;
  label: string;
  icon: ReactNode;
  /** Takes something away from the person. */
  grave?: boolean;
  onSelect: () => void;
};

/** One person in an access list: who they are, what they hold, and what the reader may change behind one button. */
export function PersonRow({
  name,
  detail,
  badge,
  menuLabel,
  actions,
}: {
  name: string;
  detail?: ReactNode;
  badge?: ReactNode;
  menuLabel: string;
  actions: PersonAction[];
}) {
  return (
    <li className="flex min-h-13 items-center gap-3 rounded-lg px-3.5 py-2 text-sm">
      <Avatar aria-hidden name={name} size="sm" />
      {/* A phone has no room beside a name and an address, so the state goes under them there. */}
      <span className="flex min-w-0 flex-1 flex-col items-start gap-1.5 sm:flex-row sm:items-center sm:gap-3">
        <span className="min-w-0 sm:flex-1">
          <span className="block font-medium wrap-anywhere">{name}</span>
          {detail}
        </span>
        {badge}
      </span>
      {actions.length > 0 ? (
        <Menu>
          <MenuTrigger asChild>
            <Button variant="ghost" size="icon" className="-mr-1.5" aria-label={menuLabel}>
              <DotsThreeIcon aria-hidden weight="bold" />
            </Button>
          </MenuTrigger>
          <MenuContent align="end">
            {actions.map(({ key, label, icon, grave, onSelect }) => (
              <MenuItem key={key} tone={grave ? "danger" : "neutral"} onSelect={onSelect}>
                {icon}
                {label}
              </MenuItem>
            ))}
          </MenuContent>
        </Menu>
      ) : (
        <span className="-mr-1.5 size-9 shrink-0" aria-hidden />
      )}
    </li>
  );
}
