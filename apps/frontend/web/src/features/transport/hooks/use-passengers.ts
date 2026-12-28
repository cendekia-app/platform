import type { RiderMark, ShuttleList, ShuttleRoute } from "@cendekia/api-client/transport";
import { onlineManager, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";

import { isClientError } from "~/api/errors";

import { dispatch } from "../api/journeys";
import { forgetMark, keepMark, loadMarks, placeOf } from "../api/pending";
import { type PendingMark, project } from "../model/manifest";

const subscribe = (changed: () => void) => onlineManager.subscribe(changed);
const useSignal = () =>
  useSyncExternalStore(subscribe, () => onlineManager.isOnline() && navigator.onLine);
export const routeKey = (unit: string) => ["transport", unit, "routes"];

// This hook is mounted per account, unit and route, including when a trip was closed on another device.
export function usePassengers(
  account: string,
  unit: string,
  route: ShuttleRoute,
  canMark: boolean,
) {
  const place = placeOf(account, unit, route.id);
  const online = useSignal();
  const client = useQueryClient();
  const [pending, set] = useState<PendingMark[]>();
  const [volatile, warn] = useState(false);
  const [fault, fail] = useState<unknown>();
  const sending = useRef(false);
  const writing = useRef(false);
  const [busy, wait] = useState(false);
  useEffect(() => {
    let live = true;
    void loadMarks(place).then(
      (rows) => {
        return live && set(rows);
      },
      () => {
        if (live) {
          warn(true);
          set([]);
        }
      },
    );
    return () => {
      live = false;
    };
  }, [place]);
  useEffect(
    () =>
      onlineManager.subscribe((back) => {
        if (back) fail((err: unknown) => (isClientError(err) ? err : undefined));
      }),
    [],
  );
  const first = pending?.[0];
  useEffect(() => {
    if (!canMark || !first || !online || sending.current || fault) return;
    sending.current = true;
    void dispatch(unit)
      .mark(route.id, first)
      .then(
        () => {
          try {
            forgetMark(place, first);
          } catch {
            warn(true);
          }
          client.setQueryData<ShuttleList>(
            routeKey(unit),
            (old) =>
              old && {
                ...old,
                items: old.items.map((item) =>
                  item.id === route.id ? project(item, [first]) : item,
                ),
              },
          );
          sending.current = false;
          return set((rows) => rows?.filter((row) => row.key !== first.key));
        },
        (err: unknown) => {
          sending.current = false;
          fail(err);
          if (isClientError(err)) void client.invalidateQueries({ queryKey: routeKey(unit) });
        },
      );
  }, [canMark, client, first, online, place, route.id, unit, fault]);

  const current = isClientError(fault) ? route : project(route, pending ?? []);
  const add = async (studentId: string, event: RiderMark["event"]) => {
    if (!pending || writing.current || !current.trip) return;
    writing.current = true;
    wait(true);
    const mark = { studentId, event, observed: new Date().toISOString() };
    const row = { mark, key: crypto.randomUUID(), version: current.version, trip: current.trip.id };
    try {
      await keepMark(place, row);
    } catch {
      warn(true);
    }
    set((rows) => [...(rows ?? []), row]);
    writing.current = false;
    wait(false);
  };
  const discard = () => {
    if (!pending || !isClientError(fault)) return;
    try {
      for (const row of pending) forgetMark(place, row);
    } catch {
      warn(true);
    }
    set([]);
    fail(undefined);
    void client.invalidateQueries({ queryKey: routeKey(unit) });
  };
  return {
    current,
    add,
    busy,
    online,
    volatile,
    pending,
    fault,
    discard,
    retry: () => fail(undefined),
  };
}
