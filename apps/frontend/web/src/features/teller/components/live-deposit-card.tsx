import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Tag } from "@cendekia/ui/components/tag";
import { UserIcon } from "@heroicons/react/24/outline";
import { useCallback, useEffect, useEffectEvent, useMemo, useRef, useState } from "react";

import { errorMessage, refusalOf } from "~/api/errors";
import { Money } from "~/components/dashboard/money";
import { useClassScope } from "~/hooks";

import { useDeskStudents, useScanCard, useTellerDeposit } from "../hooks/use-live-desk";
import { scannedCode } from "../model/card-code";
import { keyFor, type HeldKey } from "../model/submission-key";
import type { DeskStudent } from "../model/teller-deposit-repository";
import { tellerProblemOf } from "../model/teller-problem";
import { CashLink } from "./desk-layout";
import { PendingReceipt } from "./live-receipts";

const userIcon = <UserIcon />;

/** Who the desk takes a deposit for: a listed student, or the owner of a scanned card (with the card's UUID). */
type DeskPick = Pick<DeskStudent, "accountId" | "studentName"> & {
  suggestedAmount?: number;
  depositedTodayAmount?: number;
  cardId?: string;
};

/** The desk on the real API: pick a student from the day's suggestions, record the deposit, show its receipt. */
export function LiveDepositCard({ canHand }: { canHand: boolean }) {
  const { classGroupId } = useClassScope();
  const students = useDeskStudents(classGroupId);
  const [pick, setPick] = useState<DeskPick>();
  const [receipt, setReceipt] = useState<CollectiveDeposit>();
  // Unresolved submissions outlive the pick: changing student and picking the same deposit again reuses its key.
  // Each is held under its own body (account and amount), so two unresolved amounts for one student keep one key each.
  const [keys] = useState(() => new Map<string, HeldKey>());
  const clearPick = useCallback(() => setPick(undefined), []);

  // The receipt comes first: a failed refresh of the list after an accepted deposit must never discard it.
  if (receipt) {
    return (
      <LiveReceipt
        deposit={receipt}
        canHand={canHand}
        onNext={() => {
          setReceipt(undefined);
          setPick(undefined);
        }}
      />
    );
  }
  if (pick) {
    return (
      <LiveDepositForm
        key={pick.accountId}
        student={pick}
        keys={keys}
        onChange={clearPick}
        onRecorded={setReceipt}
      />
    );
  }
  if (students.error) {
    if (refusalOf(students.error) === "forbidden") {
      return (
        <EmptyState
          title={m.status_forbidden_title()}
          description={m.status_forbidden_description()}
        />
      );
    }
    throw students.error;
  }
  if (!classGroupId) return <Card className="p-5">{m.teller_choose_class()}</Card>;
  if (students.isPending) return <Card className="p-5">{m.cs_loading()}</Card>;
  if (students.data === null) return <Card className="p-5">{m.teller_unavailable()}</Card>;
  return <StudentList students={students.data} onPick={setPick} />;
}

function StudentList({
  students,
  onPick,
}: {
  students: DeskStudent[];
  onPick: (student: DeskPick) => void;
}) {
  const [query, setQuery] = useState("");
  const term = query.trim().toLowerCase();
  const matches =
    term.length < 2 ? [] : students.filter((s) => s.studentName.toLowerCase().includes(term));
  return (
    <Card>
      <CardHeader icon={userIcon} title={m.teller_student()} />
      <div className="flex flex-col gap-3 p-5">
        <CardScan onPick={onPick} />
        <Input
          id="manual-pupil"
          aria-label={m.teller_search_name()}
          placeholder={m.teller_search_name()}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        {term.length >= 2 && matches.length === 0 && (
          <p aria-live="polite" className="text-xs text-muted-foreground">
            {m.teller_empty()}
          </p>
        )}
        {matches.length > 0 && (
          <ul className="flex flex-col gap-0.5 rounded-xl bg-popover p-1 shadow-pop">
            {matches.slice(0, 20).map((student) => (
              <li key={student.accountId}>
                <button
                  type="button"
                  disabled={student.accountStatus === "closed"}
                  onClick={() => onPick(student)}
                  className="flex w-full items-center gap-3 rounded-lg px-2 py-2 text-left transition-colors hover:bg-muted disabled:opacity-60"
                >
                  <Avatar aria-hidden="true" name={student.studentName} size="sm" />
                  <span className="min-w-0 flex-1 truncate text-sm text-foreground">
                    {student.studentName}
                  </span>
                  {student.accountStatus !== "active" && (
                    <Tag>
                      {student.accountStatus === "closed" ? m.teller_closed() : m.teller_frozen()}
                    </Tag>
                  )}
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </Card>
  );
}

function CardScan({ onPick }: { onPick: (pick: DeskPick) => void }) {
  const scan = useScanCard();
  const [code, setCode] = useState("");
  const [note, setNote] = useState<string | null>(null);
  const [camera, setCamera] = useState(false);
  function lookup(value: string) {
    setCamera(false);
    if (scan.isPending || value.trim().length !== 26) return;
    setNote(null);
    setCode("");
    scan.mutate(value.trim().toUpperCase(), {
      onSettled: () => scan.reset(),
      onSuccess: (card) => {
        if (!card) setNote(m.teller_card_unknown());
        // A blocked card is told here, before any deposit is tried: the balance stays safe.
        else if (card.blocked) setNote(m.teller_card_blocked());
        else
          onPick({
            accountId: card.accountId,
            studentName: card.studentName,
            cardId: card.cardId,
            suggestedAmount: card.suggestedAmount,
            depositedTodayAmount: card.depositedTodayAmount,
          });
      },
      onError: (error) => setNote(tellerProblemOf(error) ?? errorMessage(error)),
    });
  }
  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        lookup(code);
      }}
    >
      {camera ? (
        <Camera
          onRead={lookup}
          onDenied={() => {
            setCamera(false);
            setNote(m.teller_camera_denied());
          }}
          onClose={() => setCamera(false)}
        />
      ) : (
        <Button
          type="button"
          variant="secondary"
          disabled={scan.isPending}
          onClick={() => {
            setNote(null);
            setCamera(true);
          }}
        >
          {m.teller_camera()}
        </Button>
      )}
      <Field label={m.teller_card_code()} hint={m.teller_card_hint()}>
        <Input
          value={code}
          maxLength={26}
          autoComplete="off"
          onChange={(e) => setCode(e.target.value)}
        />
      </Field>
      {note && (
        <p role="alert" className="text-sm text-destructive-ink">
          {note}
          <Button
            variant="ghost"
            type="button"
            onClick={() => document.getElementById("manual-pupil")?.focus()}
          >
            {m.savings_accounts_scan_manual()}
          </Button>
        </p>
      )}
      <Button
        type="submit"
        variant="secondary"
        className="self-start"
        loading={scan.isPending}
        disabled={scan.isPending || code.trim().length !== 26}
      >
        {m.teller_scan_card()}
      </Button>
    </form>
  );
}

function LiveDepositForm({
  student,
  keys,
  onChange,
  onRecorded,
}: {
  student: DeskPick;
  /** The unresolved submissions by their body, kept above this form so they survive "Ganti murid". */
  keys: Map<string, HeldKey>;
  onChange: () => void;
  onRecorded: (deposit: CollectiveDeposit) => void;
}) {
  const deposit = useTellerDeposit();
  const sending = deposit.isPending;
  const [amount, setAmount] = useState(student.suggestedAmount ?? 0);
  const [problem, setProblem] = useState<string | null>(null);
  const valid = amount > 0 && Number.isSafeInteger(amount);
  const formId = "teller-live-form";
  const changeAction = useMemo(
    () => (
      // A deposit in flight must finish here: its receipt is shown by the form that sent it.
      <Button size="xs" variant="ghost" disabled={sending} onClick={onChange}>
        {m.teller_change()}
      </Button>
    ),
    [onChange, sending],
  );
  return (
    <Card>
      <CardHeader icon={userIcon} title={m.teller_student()} actions={changeAction} />
      <form
        id={formId}
        className="flex flex-col gap-4 p-5"
        onSubmit={(e) => {
          e.preventDefault();
          if (!valid || deposit.isPending) return;
          setProblem(null);
          const input = {
            accountId: student.accountId,
            amount,
            ...(student.cardId && { cardId: student.cardId }),
          };
          // One key per submission: a retry of the same deposit reuses it, a changed amount gets a new one.
          const body = JSON.stringify(input);
          const held = keyFor(keys.get(body), body, () => crypto.randomUUID());
          keys.set(body, held);
          deposit.mutate(
            { input, key: held.key },
            {
              onSuccess: (recorded) => {
                // Acknowledged: the key is spent. Anything else leaves it for the retry.
                keys.delete(body);
                onRecorded(recorded);
              },
              // The refusal is told here, beside the form, in plain words; the toast of the query client stays too.
              onError: (error) => setProblem(tellerProblemOf(error) ?? errorMessage(error)),
            },
          );
        }}
      >
        <div className="flex items-center gap-3">
          <Avatar aria-hidden="true" name={student.studentName} size="lg" />
          <div className="min-w-0 flex-1">
            <strong className="block truncate text-lg font-semibold text-foreground">
              {student.studentName}
            </strong>
            <span className="text-xs text-muted-foreground">
              {(student.depositedTodayAmount ?? 0) > 0 &&
                m.teller_deposited_today({
                  amount: formatRupiah(student.depositedTodayAmount ?? 0),
                })}
            </span>
          </div>
        </div>
        <Field
          label={m.teller_amount()}
          hint={
            student.suggestedAmount
              ? m.teller_suggested({ amount: formatRupiah(student.suggestedAmount) })
              : undefined
          }
        >
          <RupiahInput value={amount} onValueChange={setAmount} />
        </Field>
        {problem && (
          <p role="alert" className="text-sm text-destructive-ink">
            {problem}
          </p>
        )}
      </form>
      <CardFooter actions>
        <Button
          type="submit"
          form={formId}
          variant="primary"
          className="ml-auto"
          loading={deposit.isPending}
          disabled={!valid}
        >
          {m.teller_record()}
        </Button>
      </CardFooter>
    </Card>
  );
}

function LiveReceipt({
  deposit,
  canHand,
  onNext,
}: {
  deposit: CollectiveDeposit;
  canHand: boolean;
  onNext: () => void;
}) {
  const line = deposit.lines?.[0];
  return (
    <Card>
      <CardHeader icon={userIcon} title={m.teller_student()} />
      <div aria-live="polite" className="flex flex-col gap-2 p-5">
        <h2 className="text-lg font-semibold">{m.teller_receipt_live()}</h2>
        {line && (
          <p className="text-sm text-muted-foreground">
            {m.teller_receipt_number()} <span className="tabular">{line.receiptNumber}</span>
          </p>
        )}
        <strong className="text-xl tabular">
          <Money value={deposit.total} size="lg" />
        </strong>
        <PendingReceipt depositId={deposit.id} number={line?.receiptNumber} />
      </div>
      <CardFooter actions>
        {canHand && <CashLink primary />}
        <Button variant={canHand ? "ghost" : "primary"} onClick={onNext}>
          {m.teller_next()}
        </Button>
      </CardFooter>
    </Card>
  );
}

// Read frames on device. Only a decoded card code is sent to the lookup endpoint.
type QRDetector = new (options: { formats: string[] }) => {
  detect: (video: HTMLVideoElement) => Promise<{ rawValue: string }[]>;
};
function Camera({
  onRead,
  onDenied,
  onClose,
}: {
  onRead: (value: string) => void;
  onDenied: () => void;
  onClose: () => void;
}) {
  const video = useRef<HTMLVideoElement>(null);
  const read = useEffectEvent(onRead);
  const denied = useEffectEvent(onDenied);
  useEffect(() => {
    let stopped = false;
    let stream: MediaStream | undefined;
    let timer: number | undefined;
    const release = () => stream?.getTracks().forEach((track) => track.stop());
    async function start() {
      try {
        const Detector = (window as Window & { BarcodeDetector?: QRDetector }).BarcodeDetector;
        if (!Detector || !navigator.mediaDevices) {
          denied();
          return;
        }
        const detector = new Detector({ formats: ["qr_code"] });
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: { ideal: "environment" } },
          audio: false,
        });
        const preview = video.current;
        if (stopped || !preview) {
          release();
          return;
        }
        preview.srcObject = stream;
        await preview.play();
        async function scan(frame: HTMLVideoElement) {
          if (stopped) return;
          try {
            const cards = await detector.detect(frame);
            if (stopped) return;
            const scanned = cards.length === 1 ? scannedCode(cards[0]?.rawValue) : undefined;
            if (scanned) {
              read(scanned);
              return;
            }
            timer = window.setTimeout(() => void scan(frame), 200);
          } catch {
            if (!stopped) denied();
          }
        }
        await scan(preview);
      } catch {
        if (!stopped) denied();
      }
    }
    void start();
    return () => {
      stopped = true;
      window.clearTimeout(timer);
      release();
    };
  }, []);
  return (
    <>
      <video className="w-full" ref={video} muted playsInline aria-label={m.teller_scan()} />
      <Button type="button" variant="ghost" onClick={onClose}>
        {m.savings_accounts_cancel()}
      </Button>
    </>
  );
}
