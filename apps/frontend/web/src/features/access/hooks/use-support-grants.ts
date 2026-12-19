import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { SupportGrantForm } from "../model/support-grant";

const grantsKey = (unit: string | null) => ["access", "support-grants", unit] as const;

/** The active unit's support grants, cached per unit so a unit switch never shows another unit's grant. */
export function useSupportGrants() {
  const { supportAccess } = useRepositories();
  const [unit] = useActiveUnit();
  return useQuery({ queryKey: grantsKey(unit), queryFn: () => supportAccess.list(unit) });
}

/** Granting and ending access; both reload the list afterwards, so the page always shows what the server holds. */
export function useSupportGrantChanges() {
  const { supportAccess } = useRepositories();
  const [unit] = useActiveUnit();
  const client = useQueryClient();
  const reload = () => client.invalidateQueries({ queryKey: grantsKey(unit) });
  const grant = useMutation({
    mutationFn: ({ form, key }: { form: SupportGrantForm; key: string }) =>
      supportAccess.create(form, key, unit),
    onSettled: reload,
  });
  const revoke = useMutation({
    mutationFn: (grantId: string) => supportAccess.revoke(grantId, unit),
    onSettled: reload,
  });
  return { grant, revoke };
}
