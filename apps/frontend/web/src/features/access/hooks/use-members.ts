import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { Member } from "../model/access-repository";
import type { MemberRole } from "../model/roles";

const membersKey = (unit: string | null) => ["access", "members", unit] as const;

/** The active unit's members, cached per unit so a unit switch never shows the previous unit's people. */
export function useMembers() {
  const { access } = useRepositories();
  const [unit] = useActiveUnit();
  return useQuery({ queryKey: membersKey(unit), queryFn: () => access.listMembers(unit) });
}

/** Changes and revocations; both reload the list afterwards, so a stale version is replaced by the current one. */
export function useMembershipChanges() {
  const { access } = useRepositories();
  const [unit] = useActiveUnit();
  const client = useQueryClient();
  const reload = () => client.invalidateQueries({ queryKey: membersKey(unit) });
  const changeRoles = useMutation({
    mutationFn: ({ member, roles }: { member: Member; roles: MemberRole[] }) =>
      access.changeRoles(member.accountId, roles, member.version, unit),
    onSettled: reload,
  });
  const revoke = useMutation({
    mutationFn: (member: Member) => access.revoke(member.accountId, member.version, unit),
    onSettled: reload,
  });
  return { changeRoles, revoke };
}
