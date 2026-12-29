import type { UnitSummary } from "@cendekia/api-client/org";
import { npsnPattern, nsmPattern } from "@cendekia/core/organization";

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

const registeredNpsn = new RegExp(`^${npsnPattern}$`);
const registeredNsm = new RegExp(`^${nsmPattern}$`);

export function validProfile(p: Profile) {
  return (
    !!p.name.trim() &&
    p.name.length <= 200 &&
    (!p.npsn || registeredNpsn.test(p.npsn)) &&
    (!p.nsm || registeredNsm.test(p.nsm)) &&
    (!p.founded || /^\d{4}$/.test(p.founded))
  );
}
