import { m } from "@cendekia/i18n/messages";
import { Avatar, AvatarStack } from "@cendekia/ui/components/avatar";
import {
  Menu,
  MenuCheckboxItem,
  MenuContent,
  MenuLabel,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { ChevronUpDownIcon } from "@heroicons/react/16/solid";

import { personById } from "../hooks/demo-tasks";
import type { TaskPerson } from "../model/task";

/** Picks one or more staff of the institution; each row names the person and their role. */
export function AssigneePicker({
  people,
  value,
  onChange,
  id,
}: {
  people: readonly TaskPerson[];
  value: string[];
  onChange: (ids: string[]) => void;
  id?: string;
}) {
  const toggle = (personId: string) =>
    onChange(
      value.includes(personId) ? value.filter((item) => item !== personId) : [...value, personId],
    );

  return (
    <Menu>
      <MenuTrigger asChild>
        <button
          id={id}
          type="button"
          className="flex h-9 w-full items-center gap-2 rounded-md bg-card px-2.5 text-left text-sm shadow-control transition-shadow outline-none focus-visible:shadow-focus"
        >
          {value.length > 0 ? (
            <AvatarStack
              names={value.map((personId) => personById(people, personId).name)}
              size="xs"
              max={4}
            />
          ) : null}
          <span className="min-w-0 flex-1 truncate">
            {value.length > 0 ? (
              value.map((personId) => personById(people, personId).name.split(" ")[0]).join(", ")
            ) : (
              <span className="text-faint-foreground">{m.tasks_field_assignees_placeholder()}</span>
            )}
          </span>
          <ChevronUpDownIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
        </button>
      </MenuTrigger>
      <MenuContent className="max-h-80 w-(--radix-dropdown-menu-trigger-width) min-w-64 overflow-y-auto">
        <MenuLabel>{m.tasks_field_assignees_group()}</MenuLabel>
        {people.map((person) => (
          <MenuCheckboxItem
            key={person.id}
            checked={value.includes(person.id)}
            onCheckedChange={() => toggle(person.id)}
            onSelect={(event) => event.preventDefault()}
          >
            <Avatar name={person.name} size="xs" />
            <span className="min-w-0 flex-1 truncate">{person.name}</span>
            <span className="shrink-0 text-xs text-muted-foreground">{person.roleLabel}</span>
          </MenuCheckboxItem>
        ))}
      </MenuContent>
    </Menu>
  );
}
