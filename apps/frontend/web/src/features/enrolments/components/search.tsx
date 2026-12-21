import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { problem } from "../model/problem";

export const control = "block h-11 w-full min-w-0 rounded-lg bg-card px-3 shadow-control";
export function numbers(nis?: string, nisn?: string) {
  return m.enrol_numbers({ nis: nis ?? "—", nisn: nisn ?? "—" });
}

export function Search({
  onSearch,
  onEdit,
}: {
  onSearch: (text: string) => void;
  onEdit?: () => void;
}) {
  const [invalid, setInvalid] = useState(false);
  return (
    <form
      autoComplete="off"
      onSubmit={(e) => {
        e.preventDefault();
        const text = (new FormData(e.currentTarget).get("search") as string).trim();
        const short = Array.from(text).length === 1 || (!text && !!onEdit);
        setInvalid(short);
        if (!short) onSearch(text);
      }}
    >
      <div className="flex items-end gap-2">
        <label className="min-w-0 flex-1">
          {m.enrol_search()}
          <Input
            name="search"
            type="search"
            maxLength={100}
            aria-invalid={invalid}
            onChange={() => {
              setInvalid(false);
              onEdit?.();
            }}
          />
        </label>
        <Button type="submit">{m.enrol_find()}</Button>
      </div>
      {invalid && <p role="alert">{m.enrol_short()}</p>}
    </form>
  );
}

export function usePager() {
  const [pages, setPages] = useState<string[]>([]);
  return {
    cursor: pages.at(-1),
    reset: () => setPages([]),
    buttons: (next?: string) =>
      (pages.length > 0 || next) && (
        <div className="flex flex-wrap gap-2">
          <Button
            type="button"
            variant="secondary"
            disabled={!pages.length}
            onClick={() => setPages(pages.slice(0, -1))}
          >
            {m.kit_page_previous()}
          </Button>
          <Button
            type="button"
            variant="secondary"
            disabled={!next}
            onClick={() => {
              if (next) setPages([...pages, next]);
            }}
          >
            {m.kit_page_next()}
          </Button>
        </div>
      ),
  };
}

export function Message({
  error,
  retry,
  empty,
}: {
  error: unknown;
  retry: () => void;
  empty?: boolean;
}) {
  if (error)
    return (
      <div role="alert">
        {problem(error)}{" "}
        <Button type="button" onClick={retry}>
          {m.period_retry()}
        </Button>
      </div>
    );
  return <output>{empty ? m.enrol_empty() : m.enrol_loading()}</output>;
}
