import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { PIN_LENGTH } from "@cendekia/ui/components/pin-input";
import { BackspaceIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";

import { savePin } from "../hooks/guardian-api";
import { easyPin, guardianProblem, identityLabel, type IdentityCheck } from "../model/guardian";
import { control } from "./student-status-dialog";
import { focus } from "./waiting";

const IDLE_MS = 60_000;
type Step = "hand-over" | "first" | "second" | "done";
type Props = {
  unit: string;
  guardian: { id: string; fullName: string };
  /** A reset asks the operator how they checked the guardian's identity. */
  reset: boolean;
  close: (saved: boolean) => void;
};

/**
 * The screen a guardian gets when staff hand over the device: it fills the window, masks every digit and has no text
 * field, so the browser has nothing to complete or remember. The digits live only in this component. They go after
 * 60 seconds without a key, when the page is hidden, on a refusal and on close.
 */
export function GuardianPinEntry({ unit, guardian, reset, close }: Props) {
  const [{ step, round }, setScreen] = useState<{ step: Step; round: number }>({
    step: "hand-over",
    round: 0,
  });
  const [presses, setPresses] = useState(0);
  const [check, setCheck] = useState<IdentityCheck | "">("");
  const [first, setFirst] = useState("");
  const [digits, setDigits] = useState("");
  const [notice, setNotice] = useState<string>();
  const save = useMutation({
    gcTime: 0,
    mutationFn: () =>
      savePin(unit, guardian.id, { first, second: digits }, reset && check ? check : undefined),
    onSuccess: () => restart("done"),
    onError: (error) => restart("hand-over", guardianProblem(error)),
  });
  const typing = step === "first" || step === "second";
  /** Every screen, also the same one again, moves focus to its title, so keys keep working and it is read out. */
  function show(screen: Step) {
    setDigits("");
    setScreen({ step: screen, round: round + 1 });
  }
  function restart(screen: Step, why?: string) {
    setFirst("");
    setNotice(why);
    show(screen);
  }
  function type(key: string) {
    if (save.isPending) return;
    setNotice(undefined);
    setPresses(presses + 1);
    if (key === "Backspace") setDigits(digits.slice(0, -1));
    else if (/^\d$/.test(key) && digits.length < PIN_LENGTH) setDigits(digits + key);
  }
  function submit() {
    if (digits.length < PIN_LENGTH || save.isPending) return;
    if (step === "first") {
      if (easyPin(digits)) return restart("first", m.family_pin_simple());
      setFirst(digits);
      return show("second");
    }
    if (digits === first) save.mutate();
    else restart("first", m.family_pin_mismatch());
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close(step === "done");
      }}
    >
      <DialogContent
        className="fixed inset-0 h-dvh max-w-none items-center justify-center overflow-y-auto rounded-none p-6"
        onInteractOutside={(event) => event.preventDefault()}
        onKeyDown={(event) => {
          if (typing && (event.key === "Backspace" || /^\d$/.test(event.key))) type(event.key);
        }}
      >
        <div className="grid w-full max-w-xs gap-5 text-center">
          <DialogTitle
            key={round}
            ref={round ? focus : undefined}
            tabIndex={-1}
            className="text-xl text-balance outline-none"
          >
            {title[step]()}
          </DialogTitle>
          <DialogDescription className="text-base">
            {description(step, guardian.fullName)}
          </DialogDescription>
          <p role="alert" className="text-sm text-destructive-ink empty:hidden">
            {notice}
          </p>
          {step === "hand-over" && reset && <Identity value={check} change={setCheck} />}
          {typing && !save.isPending && (
            <Forget
              key={round + "-" + presses}
              forget={() => restart("hand-over", m.family_pin_idle())}
            />
          )}
          {typing && <Keypad count={digits.length} type={type} clear={() => setDigits("")} />}
          {step === "hand-over" ? (
            <Button
              variant="primary"
              size="lg"
              disabled={reset && !check}
              onClick={() => restart("first")}
            >
              {m.family_pin_start()}
            </Button>
          ) : (
            typing && (
              <Button
                variant="primary"
                size="lg"
                disabled={digits.length < PIN_LENGTH || save.isPending}
                onClick={submit}
              >
                {step === "first" ? m.family_pin_continue() : m.family_pin_save()}
              </Button>
            )
          )}
          <Button size="lg" disabled={save.isPending} onClick={() => close(step === "done")}>
            {step === "done" ? m.dialog_close() : m.period_cancel()}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}

const title: Record<Step, () => string> = {
  "hand-over": m.family_pin_hand_over,
  first: m.family_pin_first,
  second: m.family_pin_second,
  done: m.family_pin_done,
};
function description(step: Step, name: string) {
  if (step === "hand-over") return m.family_pin_hand_over_note({ name });
  return step === "done" ? m.family_pin_done_note() : m.family_pin_first_note();
}

/** Calls `forget` 60 seconds after it appears and as soon as the page is hidden; a new key press replaces it. */
function Forget({ forget }: { forget: () => void }) {
  const run = useEffectEvent(forget);
  useEffect(() => {
    const hidden = () => {
      if (document.hidden) run();
    };
    const timer = setTimeout(() => run(), IDLE_MS);
    document.addEventListener("visibilitychange", hidden);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", hidden);
    };
  }, []);
  return null;
}

function Identity({
  value,
  change,
}: {
  value: IdentityCheck | "";
  change: (value: IdentityCheck | "") => void;
}) {
  return (
    <Field label={m.family_pin_identity()} htmlFor="identity-check" className="text-left">
      <select
        id="identity-check"
        className={control}
        value={value}
        onChange={(e) => change(e.target.value as IdentityCheck | "")}
      >
        <option value="">{m.pupil_blank()}</option>
        {Object.entries(identityLabel).map(([key, label]) => (
          <option key={key} value={key}>
            {label()}
          </option>
        ))}
      </select>
    </Field>
  );
}

const keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];
function Keypad({
  count,
  type,
  clear,
}: {
  count: number;
  type: (key: string) => void;
  clear: () => void;
}) {
  const key = "h-16 w-full text-xl tabular-nums";
  const digit = (value: string) => (
    <Button key={value} className={key} onClick={() => type(value)}>
      {value}
    </Button>
  );
  return (
    <>
      <div aria-hidden className="flex justify-center gap-3">
        {["a", "b", "c", "d", "e", "f"].map((slot, index) => (
          <span
            key={slot}
            className={
              "size-4 rounded-full border border-border-strong " +
              (index < count ? "bg-primary" : "")
            }
          />
        ))}
      </div>
      <output className="sr-only">{m.family_pin_filled({ count })}</output>
      <div className="grid grid-cols-3 gap-2">
        {keys.map(digit)}
        <Button className="h-16 w-full" onClick={clear}>
          {m.family_pin_clear()}
        </Button>
        {digit("0")}
        <Button
          className={key}
          aria-label={m.family_pin_delete()}
          onClick={() => type("Backspace")}
        >
          <BackspaceIcon aria-hidden />
        </Button>
      </div>
    </>
  );
}
