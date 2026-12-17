import { m } from "@cendekia/i18n/messages";

import type { Repositories } from "~/api/repositories";

import { validProfile, type Profile, type UnitRepository } from "../model/unit-repository";

type Workspace = Awaited<ReturnType<Repositories["shell"]["getWorkspace"]>>;
export function demoUnits(workspace: Workspace, unit: string | null): UnitRepository {
  const blank = (): Profile => ({
    id: "",
    version: 0,
    archived: false,
    name: "",
    status: m.institution_units_private(),
    source: "Dapodik",
    principal: "",
    accreditation: m.institution_units_none(),
    until: "",
    permit: "",
    founded: "",
    address: "",
    village: "",
    district: "",
    lat: "",
    lng: "",
    schedule: m.institution_units_morning(),
    curriculum: "Kurikulum Merdeka",
    electricity: "",
    internet: "",
    water: m.institution_units_enough(),
  });
  const all = workspace.units.map(({ id, name, level }, i): Profile => {
    const emis = ["MI", "MTS", "MA"].includes(level ?? "");
    return {
      ...blank(),
      id,
      name,
      version: 1,
      npsn: String(99000001 + i),
      nsm: emis ? String(990000000001 + i) : "",
      source: emis ? "EMIS" : "Dapodik",
      principal: "Guru " + (i + 1),
      accreditation: i % 2 ? "B" : "A",
      until: "2029-06-30",
      permit: "SK-" + (100 + i),
      founded: String(1990 + i),
      address: "Jl. Contoh " + (i + 1),
      village: "Sukamaju",
      district: "Mekarsari",
      electricity: "PLN",
      internet: "Fiber",
    };
  });
  let rows =
    unit === null
      ? workspace.acrossUnits && workspace.foundation
        ? all
        : all.slice(0, 1)
      : all.filter((row) => row.id === unit);
  return {
    blank,
    list: () => rows,
    save(p) {
      if (!validProfile(p)) return rows;
      const next = { ...p, name: p.name.trim(), version: p.version + 1 };
      rows = p.id
        ? rows.map((row) => (row.id === p.id && row.version === p.version ? next : row))
        : [{ ...next, id: "demo-" + rows.length }, ...rows];
      return rows;
    },
  };
}
