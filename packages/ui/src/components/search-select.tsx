import { m } from "@cendekia/i18n/messages";
import { CaretUpDownIcon, CheckIcon } from "@phosphor-icons/react";
import { type ReactNode, useRef, useState } from "react";

import { cn } from "../lib/utils";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "./command";
import { useFieldControl } from "./field";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";

export type SearchSelectOption = { value: string; label: string; hint?: ReactNode };

/**
 * A single choice from a list too long to scan, found by typing part of its name. Looks and sits in a Field like
 * Select; with a `name` it is sent and checked with its form.
 */
export function SearchSelect({
  options,
  value: controlled,
  defaultValue = "",
  onValueChange,
  name,
  required,
  disabled,
  placeholder = m.search_select_prompt(),
  className,
  "aria-label": label,
}: {
  options: SearchSelectOption[];
  value?: string;
  defaultValue?: string;
  onValueChange?: (value: string) => void;
  name?: string;
  required?: boolean;
  disabled?: boolean;
  placeholder?: string;
  className?: string;
  "aria-label"?: string;
}) {
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [own, setOwn] = useState(defaultValue);
  const value = controlled ?? own;
  const trigger = useRef<HTMLButtonElement>(null);
  const control = useFieldControl({});
  const picked = options.find((option) => option.value === value);
  const pick = (next: string) => {
    setOwn(next);
    onValueChange?.(next);
    setOpen(false);
  };
  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        // The list outlives its closing animation, so opening it again at once would keep the last search.
        if (next) setSearch("");
        setOpen(next);
      }}
    >
      <div className={cn("relative w-full", className)}>
        <PopoverTrigger asChild>
          <button
            ref={trigger}
            type="button"
            aria-haspopup="dialog"
            disabled={disabled}
            aria-label={label && [label, picked?.label ?? placeholder].join(": ")}
            {...control}
            className="flex h-9 w-full items-center gap-2 rounded-sm bg-card px-3 text-left text-sm shadow-control transition-shadow outline-none hover:shadow-control-hover focus-visible:shadow-focus disabled:cursor-not-allowed disabled:bg-subtle disabled:opacity-60 aria-expanded:shadow-focus aria-invalid:shadow-danger-ring pointer-coarse:h-11"
          >
            <span className={cn("min-w-0 flex-1 truncate", !picked && "text-faint-foreground")}>
              {picked?.label ?? placeholder}
            </span>
            <CaretUpDownIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
          </button>
        </PopoverTrigger>
        {name && (
          <input
            name={name}
            value={value}
            onChange={(event) => pick(event.target.value)}
            onFocus={() => trigger.current?.focus()}
            required={required}
            disabled={disabled}
            tabIndex={-1}
            aria-hidden="true"
            className="pointer-events-none absolute bottom-0 left-1/2 size-px opacity-0"
          />
        )}
      </div>
      <PopoverContent
        align="start"
        className="w-(--radix-popover-trigger-width) min-w-64 overflow-hidden p-0"
      >
        <Command>
          <CommandInput placeholder={m.toolbar_search()} value={search} onValueChange={setSearch} />
          <CommandList className="max-h-64">
            <CommandEmpty>{m.search_select_none()}</CommandEmpty>
            <CommandGroup>
              {options.map((option) => (
                <CommandItem
                  key={option.value}
                  value={`${option.label} ${option.value}`}
                  onSelect={() => pick(option.value)}
                >
                  <span className="min-w-0 flex-1 truncate">{option.label}</span>
                  {option.hint && (
                    <span className="text-xs text-faint-foreground">{option.hint}</span>
                  )}
                  {option.value === value && (
                    <CheckIcon className="size-4 text-primary" aria-hidden />
                  )}
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
