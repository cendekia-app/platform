import { getUnitProfile } from "@cendekia/api-client/org";
import { useQuery } from "@tanstack/react-query";

import { json } from "~/api/desk-requests";

/** The school's name, number and address for the head of a printed document. */
export function useLetterhead(unit: string) {
  return useQuery({
    queryKey: ["org", unit, "letterhead"],
    queryFn: async () => {
      const result = await getUnitProfile(json(unit));
      if (result.status !== 200) throw new Error("getUnitProfile");
      const { unit: school, address } = result.data;
      return {
        name: school.name,
        number: school.npsn ?? "",
        address: address
          ? [address.street, address.village, address.district, address.regency, address.province]
              .filter(Boolean)
              .join(", ")
          : "",
      };
    },
    staleTime: 5 * 60_000,
  });
}
