import { createContext, use } from "react";

/** What a page needs of the header's class selector: the class group chosen in the URL, by name, when there is one. */
export type PageClassScope = {
  /** True when the URL named a class group on this page. */
  chosen: boolean;
  /** The chosen class group's name ("7A"); null for "Semua kelas", a child or nothing. */
  className: string | null;
  /** The chosen class group's id, for API filters (`classGroupId`); null for "Semua kelas", a child or nothing. */
  classGroupId: string | null;
};

/** Provided by the shell, which resolves the scope once per page; "nothing chosen" outside it. */
export const ClassScopeContext = createContext<PageClassScope>({
  chosen: false,
  className: null,
  classGroupId: null,
});

/** The class a page narrows its records by, only when `chosen`; until then the API's own relation filter is the scope. */
export function useClassScope(): PageClassScope {
  return use(ClassScopeContext);
}
