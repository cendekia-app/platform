import { useEffect, useRef, useState } from "react";

const shortest = 2;
const settle = 300;

type Page = { token: string; term: string; cursors: readonly string[] };
const open = (term: string, cursors: readonly string[]): Page => ({
  token: crypto.randomUUID(),
  term,
  cursors,
});

/**
 * Search and paging for a list of people. A name typed here, and a cursor that carries one, never reaches a query key,
 * the address or the browser history: `token` stands for them. The search runs once typing settles, from two characters.
 */
export function usePrivateList() {
  const [text, setText] = useState("");
  const [page, setPage] = useState(() => open("", []));
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  function search(term: string) {
    clearTimeout(timer.current);
    if (Array.from(term).length < shortest && term !== "") return;
    if (term !== page.term) setPage(open(term, []));
  }
  return {
    /** Stands for the term and the page in a query key. */
    token: page.token,
    term: page.term,
    cursor: page.cursors.at(-1),
    text,
    tooShort: Array.from(text.trim()).length === 1,
    type: (value: string) => {
      setText(value);
      clearTimeout(timer.current);
      const term = value.trim();
      if (term === "") search("");
      else timer.current = setTimeout(() => search(term), settle);
    },
    /** Runs the search at once, for Enter. */
    submit: () => search(text.trim()),
    /** Back to the first page, after a filter changed. */
    restart: () => setPage((current) => open(current.term, [])),
    previous: page.cursors.length
      ? () => setPage(open(page.term, page.cursors.slice(0, -1)))
      : undefined,
    next: (cursor: string) => setPage(open(page.term, [...page.cursors, cursor])),
  };
}

export type PrivateList = ReturnType<typeof usePrivateList>;
