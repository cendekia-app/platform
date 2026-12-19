import { ApiError } from "@cendekia/api-client";

import type { AccessRepository, Member } from "~/features/access";

const problem = (status: number, title: string, code: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`);

const self = "demo-self";

/** Synthetic members of a demo unit: the caller (a principal), the one operator, and one of each other role. */
const seed = (): Member[] => [
  {
    accountId: self,
    name: "Hana Prameswari",
    roles: ["principal"],
    readOnly: false,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-board",
    name: "Alya Kusuma",
    roles: ["foundation_board"],
    readOnly: true,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-operator",
    name: "Dewi Lestari",
    roles: ["operator"],
    readOnly: false,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-treasurer",
    name: "Siti Rahmawati",
    roles: ["treasurer"],
    readOnly: false,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-teller",
    name: "Fajar Hidayat",
    roles: ["teller"],
    readOnly: false,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-homeroom",
    name: "Yusuf Hakim",
    roles: ["homeroom_teacher", "teller"],
    readOnly: false,
    active: true,
    version: 1,
  },
  {
    accountId: "demo-leave",
    name: "Rizky Saputra",
    roles: ["teller"],
    readOnly: false,
    active: false,
    version: 1,
  },
];

const keepsOperator = (list: Member[], gone: Member, roles: readonly string[]) =>
  !gone.roles.includes("operator") ||
  roles.includes("operator") ||
  list.some((m) => m !== gone && m.active && m.roles.includes("operator"));
const lastOperator = () =>
  problem(422, "Unit harus punya setidaknya satu operator aktif", "last-operator");

/**
 * The demo access adapter: one member list per unit, kept in memory, refusing like the API does: the caller's own
 * row, the last operator, and a stale version.
 */
export function createDemoAccess(): AccessRepository {
  const units = new Map<string, Member[]>();
  const of = (unitId: string | null) => {
    const key = unitId ?? "";
    let list = units.get(key);
    if (!list) units.set(key, (list = seed()));
    return list;
  };
  const find = (unitId: string | null, accountId: string, version: number) => {
    const list = of(unitId);
    const member = list.find((m) => m.accountId === accountId);
    if (!member) throw problem(404, "Tidak ditemukan", "not-found");
    if (accountId === self)
      throw problem(422, "Persetujuan harus oleh orang lain", "same-person-refused");
    if (member.version !== version) throw problem(412, "Data sudah berubah", "version-conflict");
    return { list, member };
  };
  return {
    listMembers: async (unitId) => ({ members: structuredClone(of(unitId)), selfId: self }),
    async changeRoles(accountId, roles, version, unitId) {
      const { list, member } = find(unitId, accountId, version);
      if (!keepsOperator(list, member, roles)) throw lastOperator();
      member.roles = roles;
      member.version += 1;
      return structuredClone(member);
    },
    async revoke(accountId, version, unitId) {
      const { list, member } = find(unitId, accountId, version);
      if (!keepsOperator(list, member, [])) throw lastOperator();
      list.splice(list.indexOf(member), 1);
    },
  };
}
