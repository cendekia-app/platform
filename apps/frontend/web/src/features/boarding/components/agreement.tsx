import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { GuardianWordFields, type WordVia } from "~/components/forms/guardian-word-fields";

import { boardingApi, keys } from "../hooks/boarding-api";

/** Which verified guardian agreed and how. Nobody else's word counts (0063 FR-006). */
export function Agreement({
  label,
  unit,
  student,
  via,
  onVia,
  error,
  changed,
}: {
  label: string;
  unit: string;
  student: string;
  via: WordVia;
  /** Left out when the guardian is there in person. */
  onVia?: ((via: WordVia) => void) | undefined;
  error: string | undefined;
  changed: () => void;
}) {
  const query = useQuery({
    queryKey: keys.options(unit, student),
    queryFn: () => boardingApi.options(unit, student),
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {({ guardians }) => (
        <GuardianWordFields
          label={label}
          guardians={guardians}
          via={via}
          onVia={onVia}
          error={error}
          changed={changed}
        />
      )}
    </ListState>
  );
}
