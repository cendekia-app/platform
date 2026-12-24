import { listInstitutions, type Institution } from "@cendekia/api-client/org";
import { useQuery } from "@tanstack/react-query";

import { everyPage, ok, readOptions } from "./console-api";

/** The institutions of a foundation; each groups some of its schools. */
export const useInstitutions = (foundation: string) =>
  useQuery({
    queryKey: ["institutions", foundation],
    queryFn: () =>
      everyPage<Institution>((cursor) =>
        ok(listInstitutions({ foundationId: foundation, cursor, limit: 200 }, readOptions)),
      ),
  });
