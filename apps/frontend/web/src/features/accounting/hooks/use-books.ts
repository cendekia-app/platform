import { useQuery } from "@tanstack/react-query";

import { booksApi, keys } from "./books-api";

/** The calendar, accounts and funds; every accounting page starts from them. */
export const useBooks = (unit: string) =>
  useQuery({ queryKey: keys.books(unit), queryFn: () => booksApi.books(unit) });
