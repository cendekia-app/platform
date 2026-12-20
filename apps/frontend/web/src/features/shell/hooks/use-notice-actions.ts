import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState, useLayoutEffect, useRef } from "react";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { DeliveryStatus } from "../model/deliveries";
import type { Notice } from "../model/shell-repository";
import { shellQueryKey, useShell } from "./use-shell";

export function useNoticeActions() {
  const { shell } = useRepositories();
  const [unit] = useActiveUnit();
  const { context, noticesStatus } = useShell();
  const client = useQueryClient();
  const navigate = useNavigate();
  const current = useRef(unit);
  useLayoutEffect(() => {
    current.current = unit;
    return () => {
      current.current = null;
    };
  }, [unit]);
  const writable =
    noticesStatus === "success" &&
    context &&
    !context.access.readOnly &&
    context.access.permissions.some((p) => p.key === "notify.notification.update");
  const read = useMutation({
    mutationFn: async (item: Notice) => {
      if (writable && unit && item.unread) await shell.markNoticeRead?.(unit, item.id);
      return item.path;
    },
    onSuccess: async (path) => {
      await client.invalidateQueries({ queryKey: [...shellQueryKey, "notices", unit] });
      if (current.current === unit && path && /^\/[a-zA-Z0-9_-]/.test(path))
        await navigate({ to: path as never, search: true });
    },
  });
  return { read, writable };
}

export function useDeliveryLog(unit: string) {
  const { shell } = useRepositories();
  const client = useQueryClient();
  const [status, setStatus] = useState<DeliveryStatus>();
  const [cursors, setCursors] = useState<string[]>([]);
  const cursor = cursors.at(-1);
  const key = [...shellQueryKey, "deliveries", unit];
  const log = useQuery({
    queryKey: [...key, status, cursor],
    queryFn: () =>
      shell.deliveries?.list(unit, status, cursor) ??
      Promise.reject(new Error("Delivery log unavailable")),
    enabled: !!unit,
  });
  const [keys] = useState(() => new Map<string, string>());
  const retry = useMutation({
    mutationFn: async (id: string) => {
      const request = keys.get(id) ?? crypto.randomUUID();
      keys.set(id, request);
      if (!shell.deliveries) throw new Error("Delivery log unavailable");
      await shell.deliveries.retry(unit, id, request);
      keys.delete(id);
    },
    onSuccess: async () => {
      setCursors([]);
      setStatus(undefined);
      await client.invalidateQueries({ queryKey: key });
    },
  });
  return {
    log,
    retry,
    status,
    cursors,
    setCursors,
    filter: (value: DeliveryStatus | undefined) => {
      setStatus(value);
      setCursors([]);
    },
  };
}
