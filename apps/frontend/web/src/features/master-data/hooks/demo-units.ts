import { m } from "@cendekia/i18n/messages";

import type { Repositories } from "~/api/repositories";

import { validProfile, type Profile, type UnitRepository } from "../model/unit-repository";

type Workspace = Awaited<ReturnType<Repositories["shell"]["getWorkspace"]>>;

const DEMO_PRINCIPALS = [
  "Siti Rahmawati, S.Pd.",
  "Drs. Ahmad Fauzi",
  "Hj. Nurul Hidayah, M.Pd.",
  "Hendra Wijaya, S.Pd.",
  "Dewi Lestari, M.Pd.",
];

const DEMO_ADDRESSES = [
  "Jl. Pendidikan No. 12",
  "Jl. Cendekia Raya No. 8",
  "Jl. Merdeka Selatan No. 24",
  "Jl. Melati Indah No. 5",
  "Jl. Diponegoro No. 19",
];

const blank = (): Profile => ({
  id: "",
  version: 0,
  archived: false,
  name: "",
  npsn: "",
  nsm: "",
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

export function demoUnits(workspace: Workspace, unit: string | null): UnitRepository {
  const all = workspace.units.map(({ id, name, level }, i): Profile => {
    const emis = ["MI", "MTS", "MA"].includes(level ?? "");
    return {
      ...blank(),
      id,
      name,
      version: 1,
      npsn: String(20201901 + i),
      nsm: emis ? String(111232730001 + i) : "",
      source: emis ? "EMIS" : "Dapodik",
      principal: DEMO_PRINCIPALS[i % DEMO_PRINCIPALS.length] ?? "Kepala Sekolah",
      accreditation: i % 3 === 2 ? "B" : "A",
      until: "2029-06-30",
      permit: `421.2/${String(104 + i)}/Disdik/${String(2016 + i)}`,
      founded: String(2004 + i * 3),
      address: DEMO_ADDRESSES[i % DEMO_ADDRESSES.length] ?? "Jl. Pendidikan No. 1",
      village: "Sukamaju",
      district: "Cidadap, Kota Bandung",
      electricity: "PLN 4.400 VA",
      internet: "Fiber 100 Mbps",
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
        : [{ ...next, id: `demo-${String(rows.length)}` }, ...rows];
      return rows;
    },
  };
}
