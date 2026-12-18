import type { UnitSummary } from "@cendekia/api-client/org";

export type Profile = Pick<UnitSummary, "id" | "name" | "npsn" | "nsm" | "version"> & {
  archived: boolean;
  status: string;
  source: string;
  principal: string;
  accreditation: string;
  until: string;
  permit: string;
  founded: string;
  address: string;
  village: string;
  district: string;
  lat: string;
  lng: string;
  schedule: string;
  curriculum: string;
  electricity: string;
  internet: string;
  water: string;
};
export interface UnitRepository {
  list(): Profile[];
  blank(): Profile;
  save(profile: Profile): Profile[];
}
export function validProfile(p: Profile) {
  return (
    !!p.name.trim() &&
    p.name.length <= 200 &&
    (!p.npsn || /^[0-9A-Z]{8}$/.test(p.npsn)) &&
    (!p.nsm || /^\d{12}$/.test(p.nsm)) &&
    (!p.founded || /^\d{4}$/.test(p.founded))
  );
}
