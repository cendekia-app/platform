import { m } from "@cendekia/i18n/messages";
import { useRef, useState, type ReactNode } from "react";

import { Button } from "./button";

type Decision = { summary: ReactNode; submit: (key: string) => Promise<void> };
type Props = {
  children?: ReactNode;
  label: string;
  prepare: (data: FormData) => Decision | null;
  refresh: () => Promise<void>;
  refusal: (error: unknown) => string | undefined;
};

// Freeze both payload and key until the server gives a definite answer.
export function ConfirmedForm({ children, label, prepare, refresh, refusal }: Props) {
  const [decision, setDecision] = useState<Decision & { key: string }>();
  const [busy, setBusy] = useState(false);
  const [unknown, setUnknown] = useState(false);
  const [message, setMessage] = useState("");
  const form = useRef<HTMLFormElement>(null);
  const lock = useRef(false);
  async function confirm() {
    if (!decision || lock.current) return;
    lock.current = true;
    setBusy(true);
    let result: string = m.prepaid_saved();
    try {
      await decision.submit(decision.key);
      form.current?.reset();
    } catch (error) {
      const reason = refusal(error);
      if (!reason) {
        setUnknown(true);
        setMessage(m.prepaid_unknown());
        setBusy(false);
        lock.current = false;
        return;
      }
      result = reason;
    }
    setMessage(result);
    try {
      await refresh();
    } finally {
      setUnknown(false);
      setDecision(undefined);
      setBusy(false);
      lock.current = false;
    }
  }
  return (
    <form
      ref={form}
      className="grid min-w-0 gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (decision || busy) return;
        const next = prepare(new FormData(event.currentTarget));
        setMessage(next ? "" : m.prepaid_invalid());
        if (next) setDecision({ ...next, key: crypto.randomUUID() });
      }}
    >
      <fieldset disabled={!!decision} className="grid min-w-0 gap-3">
        {children}
      </fieldset>
      {decision ? (
        <div className="grid gap-2 rounded-xl bg-muted p-3 wrap-anywhere">
          <strong>{label}</strong>
          {decision.summary}
          <div className="flex flex-wrap gap-2">
            <Button type="button" loading={busy} onClick={() => void confirm()}>
              {unknown ? m.prepaid_retry() : m.prepaid_confirm()}
            </Button>
            {!unknown && (
              <Button
                type="button"
                variant="secondary"
                disabled={busy}
                onClick={() => setDecision(undefined)}
              >
                {m.prepaid_back()}
              </Button>
            )}
          </div>
        </div>
      ) : (
        <Button type="submit" className="w-fit">
          {label}
        </Button>
      )}
      {message && <output>{message}</output>}
    </form>
  );
}
