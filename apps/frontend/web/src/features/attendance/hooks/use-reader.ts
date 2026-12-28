import { ApiError } from "@cendekia/api-client";
import type { GateFeedback } from "@cendekia/api-client/attendance";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { useRepositories } from "~/providers/repositories";

import { ageSeconds, restoreReader, type Reader, type Scan } from "../model/scans";

const storageKey = "cendekia.gate.reader";
type Issue = "storage" | "expired" | "refused" | "revoked";

function read(): Reader | null | "storage" {
  try {
    return restoreReader(localStorage.getItem(storageKey));
  } catch {
    return "storage";
  }
}

/** Save before sending, then remove only the acknowledged scan. Never show feedback for an older pupil. */
export function useReader() {
  const { gate } = useRepositories();
  const [initial] = useState(read);
  const restored = initial === "storage" ? null : initial;
  const reader = useRef(restored);
  const [paired, setPaired] = useState(!!restored);
  const [issue, warn] = useState<Issue | undefined>(initial === "storage" ? "storage" : undefined);
  const [waiting, count] = useState(restored?.pending.length ?? 0);
  const [delayed, setDelayed] = useState(waiting > 0);
  const queued = waiting > 0;
  useEffect(() => {
    if (!queued) return undefined;
    const timer = window.setTimeout(() => setDelayed(true), 700);
    return () => window.clearTimeout(timer);
  }, [queued]);
  const [feedback, show] = useState<GateFeedback>();
  const sending = useRef(false);
  const latest = useRef<string | undefined>(undefined);
  const hide = useRef<number | undefined>(undefined);

  function save(data: Reader | null) {
    try {
      // A second tab must never replace a newer pairing or drop its unsent scans.
      const saved = localStorage.getItem(storageKey);
      if (saved !== (reader.current ? JSON.stringify(reader.current) : null)) {
        warn("storage");
        return false;
      }

      if (data) localStorage.setItem(storageKey, JSON.stringify(data));
      else localStorage.removeItem(storageKey);
      reader.current = data;
      count(data?.pending.length ?? 0);
      if (!data?.pending.length) setDelayed(false);
      setPaired(!!data);
      return true;
    } catch {
      warn("storage");
      return false;
    }
  }
  function connect(token: string) {
    if (save({ token, pending: [] })) warn(undefined);
  }
  function flash(value: GateFeedback) {
    window.clearTimeout(hide.current);
    show(value);
    hide.current = window.setTimeout(() => show(undefined), value.arrival ? 1100 : 2800);
  }

  async function send(token: string, scan: Scan) {
    const age = ageSeconds(scan, Date.now());
    if (age === null) {
      warn("expired");
      return true;
    }
    try {
      const result = await gate.tap(token, scan.key, { code: scan.code, ageSeconds: age });
      if (latest.current === scan.key && Date.now() - scan.at < 3000) flash(result);
      else if (!result.arrival) warn("refused");
      return true;
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        if (save(null)) warn("revoked");
      } else if (error instanceof ApiError && error.status === 422) {
        warn("refused");
        return true;
      }
      return false;
    }
  }

  async function sendNext(): Promise<void> {
    const active = reader.current;
    const scan = active?.pending[0];
    if (!active || !scan || !(await send(active.token, scan))) return;
    // Another card may have arrived during the upload.
    const current = reader.current;
    if (!current || current.token !== active.token) return;
    if (save({ ...current, pending: current.pending.filter((row) => row.key !== scan.key) }))
      return sendNext();
  }

  async function flush() {
    if (sending.current || !reader.current?.pending.length) return;
    sending.current = true;
    try {
      await sendNext();
    } finally {
      sending.current = false;
    }
  }

  const retry = useEffectEvent(() => void flush());
  useEffect(() => {
    const online = () => retry();
    const timer = window.setInterval(online, 10000);
    window.addEventListener("online", online);
    online();
    return () => {
      window.clearInterval(timer);
      window.clearTimeout(hide.current);
      window.removeEventListener("online", online);
    };
  }, []);

  function capture(code: string) {
    const active = reader.current;
    if (!active) return;
    const scan = { code, key: crypto.randomUUID(), at: Date.now() };
    latest.current = scan.key;
    show(undefined);
    if (save({ ...active, pending: [...active.pending, scan] })) void flush();
  }
  return {
    paired,
    issue,
    waiting: delayed ? waiting : 0,
    feedback,
    capture,
    connect,
    flush,
    help: () => {
      latest.current = undefined;
      flash({});
    },
  };
}
