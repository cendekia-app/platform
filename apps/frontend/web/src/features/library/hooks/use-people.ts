import type { LibraryChoice } from "@cendekia/api-client/library";
import { useQuery } from "@tanstack/react-query";

import { keys, libraryApi } from "./library-api";

const none: LibraryChoice[] = [];

/** The classes and the staff of today, and the pupils of the chosen class. */
export function usePeople(unit: string, classId = "") {
  const all = useQuery({
    queryKey: keys.people(unit),
    queryFn: () => libraryApi.people(unit),
  });
  const pupils = useQuery({
    queryKey: keys.people(unit, classId),
    queryFn: () => libraryApi.people(unit, classId),
    enabled: classId !== "",
  });
  return {
    classes: all.data?.classes ?? none,
    staff: all.data?.staff ?? none,
    pupils: pupils.data?.pupils ?? none,
    failure: all.error ?? pupils.error,
  };
}
