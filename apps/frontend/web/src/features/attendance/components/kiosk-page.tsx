import { ApiError } from "@cendekia/api-client";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { InputOTP, InputOTPGroup, InputOTPSlot } from "@cendekia/ui/components/input-otp";
import { Notice } from "@cendekia/ui/components/notice";
import {
  CameraIcon,
  CheckCircleIcon,
  ContactlessPaymentIcon,
  LinkIcon,
  KeyboardIcon,
  ArrowRightIcon,
} from "@phosphor-icons/react";
import { useCallback, useRef, useState, useMemo } from "react";

import { CodeCamera } from "~/components/desk/code-camera";
import { scannedCode } from "~/lib/card-code";
import { useRepositories } from "~/providers/repositories";

import { useReader } from "../hooks/use-reader";
import { gateSecret, scanCode } from "../model/scans";

function PairReader({ connect }: { connect: (token: string) => void }) {
  const { gate } = useRepositories();
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  async function pair() {
    if (busy) return;
    if (!/^[a-f0-9]{16}$/.test(code)) {
      setError(m.gate_bad_code());
      input.current?.focus();
      return;
    }
    setBusy(true);
    const token = gateSecret(32);
    try {
      await gate.pair({ code, token });
      connect(token);
    } catch (e) {
      setError(e instanceof ApiError && e.status === 401 ? m.gate_pair_failed() : m.gate_retry());
      input.current?.focus();
    } finally {
      setBusy(false);
    }
  }
  return (
    <form
      noValidate
      className="mx-auto flex w-full max-w-md flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        void pair();
      }}
    >
      <h1 className="text-2xl font-semibold">{m.gate_connect()}</h1>
      <Field
        label={m.gate_code()}
        hint={m.gate_enter()}
        error={error || undefined}
        htmlFor="pair-code"
      >
        <InputOTP
          id="pair-code"
          ref={input}
          maxLength={16}
          inputMode="text"
          pushPasswordManagerStrategy="none"
          pattern="^[a-fA-F0-9]*$"
          invalid={!!error}
          autoCapitalize="none"
          value={code}
          onChange={(v) => {
            setCode(v.toLowerCase());
            setError("");
          }}
          containerClassName="flex-col"
        >
          {[0, 8].map((start) => (
            <InputOTPGroup className="w-full" key={start}>
              {Array.from({ length: 8 }, (_, i) => (
                <InputOTPSlot key={start + i} index={start + i} />
              ))}
            </InputOTPGroup>
          ))}
        </InputOTP>
      </Field>
      <Button loading={busy} type="submit" variant="primary">
        <LinkIcon aria-hidden />
        {m.gate_connect()}
      </Button>
    </form>
  );
}

function ScanForm({
  manual,
  camera,
  feedback,
  scan,
  focusField,
}: {
  manual: boolean;
  camera: boolean;
  feedback: ReturnType<typeof useReader>["feedback"];
  scan: (raw: string) => void;
  focusField: (field: HTMLInputElement | null) => void;
}) {
  return (
    <form
      noValidate
      autoComplete="off"
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        const field = e.currentTarget.elements.namedItem("code");
        if (field instanceof HTMLInputElement) scan(field.value);
      }}
    >
      {manual || camera ? (
        <h1 className="text-center text-2xl font-semibold sm:text-4xl">
          {manual ? m.gate_type() : m.gate_scan()}
        </h1>
      ) : (
        <div className="relative rounded-xl has-focus-visible:shadow-focus">
          <input
            ref={focusField}
            name="code"
            aria-label={m.gate_number()}
            className="absolute inset-0 size-full cursor-default opacity-0"
            inputMode="none"
            onBlur={(event) => {
              // A tap on the wall of the kiosk must not disconnect the keyboard reader.
              if (!event.relatedTarget) {
                const field = event.currentTarget;
                queueMicrotask(() => field.focus());
              }
            }}
            spellCheck={false}
            autoComplete="off"
            maxLength={31}
          />
          <div
            aria-live="polite"
            aria-atomic="true"
            className="flex min-h-60 flex-col items-center justify-center gap-3 px-2 py-4 text-center wrap-anywhere"
          >
            {feedback?.arrival ? (
              <>
                <CheckCircleIcon aria-hidden className="size-20 text-success-ink" />
                <h1 className="text-4xl font-semibold sm:text-6xl">
                  {feedback.firstName} {feedback.className}
                </h1>
                <p className="text-2xl font-semibold tabular-nums sm:text-4xl">
                  {m.gate_feedback({ time: feedback.arrival.localTime })}
                </p>
              </>
            ) : feedback ? (
              <h1 className="text-2xl font-semibold sm:text-4xl">{m.gate_help_detail()}</h1>
            ) : (
              <>
                <ContactlessPaymentIcon className="size-20" aria-hidden />
                <h1 className="text-4xl font-semibold sm:text-6xl">{m.gate_ready()}</h1>
              </>
            )}
          </div>
        </div>
      )}
      {manual && (
        <div className="grid gap-3 sm:grid-cols-[1fr_auto] sm:items-end">
          <Field label={m.gate_number()}>
            <Input
              ref={focusField}
              name="code"
              maxLength={31}
              spellCheck={false}
              autoComplete="off"
              autoCapitalize="characters"
            />
          </Field>
          <Button type="submit" variant="primary">
            <ArrowRightIcon aria-hidden />
            {m.gate_send()}
          </Button>
        </div>
      )}
    </form>
  );
}

function ScanDesk({ reader }: { reader: ReturnType<typeof useReader> }) {
  const [manual, typeCode] = useState(false);
  const [camera, open] = useState(false);
  const [denied, setDenied] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const { feedback, waiting } = reader;
  const focusField = useCallback((field: HTMLInputElement | null) => {
    input.current = field;
    field?.focus();
  }, []);
  function scan(raw: string) {
    const code = scanCode(raw);
    if (input.current) input.current.value = "";
    if (code) reader.capture(code);
    else reader.help();
    typeCode(false);
    open(false);
    input.current?.focus();
  }
  const retry = useMemo(
    () => (
      <Button
        onClick={() => {
          void reader.flush();
          input.current?.focus();
        }}
      >
        {m.gate_sync()}
      </Button>
    ),
    [reader],
  );
  return (
    <section className="mx-auto flex w-full max-w-2xl flex-col gap-6">
      <ScanForm
        manual={manual}
        camera={camera}
        feedback={feedback}
        scan={scan}
        focusField={focusField}
      />
      {waiting > 0 && (
        <Notice
          tone="warning"
          title={m.gate_queued({ count: formatNumber(waiting) })}
          action={retry}
        />
      )}
      {camera ? (
        <CodeCamera
          label={m.gate_scan()}
          accept={scannedCode}
          onRead={scan}
          onDenied={() => {
            open(false);
            setDenied(true);
          }}
          onClose={() => open(false)}
        />
      ) : (
        <>
          {denied && <Notice title={m.gate_denied()} tone="warning" />}
          <div className="flex flex-wrap justify-center gap-3">
            {manual ? (
              <Button onClick={() => typeCode(false)}>{m.gate_back()}</Button>
            ) : (
              <>
                <Button onClick={() => open(true)}>
                  <CameraIcon aria-hidden />
                  {m.gate_scan()}
                </Button>
                <Button onClick={() => typeCode(true)}>
                  <KeyboardIcon aria-hidden />
                  {m.gate_type()}
                </Button>
              </>
            )}
            <Button
              variant="ghost"
              onClick={() => {
                typeCode(false);
                reader.help();
                input.current?.focus();
              }}
            >
              {m.gate_help()}
            </Button>
          </div>
        </>
      )}
    </section>
  );
}

/** A separate entry point. No account, staff navigation, or pupil directory. */
export function KioskPage() {
  const reader = useReader();
  const messages = {
    storage: m.gate_unavailable,
    revoked: m.gate_need_pair,
    expired: m.gate_past,
    refused: m.gate_rejected,
  };
  return (
    <main className="flex min-h-dvh flex-col justify-center gap-6 bg-page p-4 text-foreground sm:p-8">
      {reader.issue && <Notice title={messages[reader.issue]()} tone="warning" />}
      {reader.issue !== "storage" &&
        (reader.paired ? <ScanDesk reader={reader} /> : <PairReader connect={reader.connect} />)}
    </main>
  );
}
