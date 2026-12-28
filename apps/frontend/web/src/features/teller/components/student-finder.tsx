import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Tag, Tags } from "@cendekia/ui/components/tag";
import { QrCodeIcon, UserIcon, WarningCircleIcon } from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";

import { errorMessage } from "~/api/errors";
import { CodeCamera } from "~/components/desk/code-camera";
import { scannedCode } from "~/lib/card-code";

import { useScanCard } from "../hooks/use-live-desk";
import type { DeskStudent } from "../model/teller-deposit-repository";
import { tellerProblemOf } from "../model/teller-problem";

const userIcon = <UserIcon />;
const SHOWN = 8;

/** Who the desk serves: a student found by name, or the owner of a scanned card (with the card's UUID). */
export type DeskPick = DeskStudent & { cardId?: string };

/** One field finds a student by name or by card; a USB card reader types into the same field. */
export function StudentFinder({
  students,
  onPick,
}: {
  students: DeskStudent[];
  onPick: (student: DeskPick) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  // The desk serves a queue: every new student starts with typing or a card reader, never with a click.
  useEffect(() => input.current?.focus(), []);
  const [text, setText] = useState("");
  const [camera, setCamera] = useState(false);
  const [note, setNote] = useState<string>();
  const scan = useScanCard();

  const query = text.trim().toLowerCase();
  const matches =
    query.length < 2 || scan.isPending
      ? []
      : students.filter((s) =>
          `${s.studentName} ${s.className ?? ""}`.toLowerCase().includes(query),
        );
  const open = matches.filter((student) => student.status !== "closed");

  function refuse(message: string) {
    setNote(message);
    setCamera(false);
    input.current?.focus();
  }

  function lookup(code: string) {
    if (scan.isPending) return;
    setCamera(false);
    setNote(undefined);
    scan.mutate(code, {
      onSettled: () => setText(""),
      onSuccess: (card) => {
        if (!card) return refuse(m.teller_card_unknown());
        // A blocked card is told here, before any deposit is tried: the balance stays safe.
        if (card.blocked) return refuse(m.teller_card_is_blocked());
        const known = students.find((student) => student.accountId === card.accountId);
        const { blocked: _, ...student } = card;
        onPick({ ...student, className: known?.className ?? null });
      },
      onError: (error) => refuse(tellerProblemOf(error) ?? errorMessage(error)),
    });
  }

  return (
    <Card>
      <CardHeader icon={userIcon} title={m.teller_student()} />
      <form
        className="flex flex-col gap-4 p-5"
        onSubmit={(event) => {
          event.preventDefault();
          const code = scannedCode(text.trim().toUpperCase());
          if (code) lookup(code);
          else if (open.length === 1 && open[0]) onPick(open[0]);
        }}
      >
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <Field label={m.teller_find()} className="min-w-0 flex-1">
            <Input
              ref={input}
              type="search"
              autoComplete="off"
              spellCheck={false}
              value={text}
              onChange={(event) => {
                setNote(undefined);
                setText(event.target.value);
              }}
            />
          </Field>
          {!camera && (
            <Button
              type="button"
              variant="primary"
              loading={scan.isPending}
              onClick={() => {
                setNote(undefined);
                setCamera(true);
              }}
            >
              <QrCodeIcon />
              {m.teller_scan_card()}
            </Button>
          )}
        </div>
        {note && (
          <p role="alert" className="flex items-center gap-2 text-sm text-destructive-ink">
            <WarningCircleIcon aria-hidden weight="fill" className="size-4 shrink-0" />
            {note}
          </p>
        )}
        {camera && (
          <CodeCamera
            label={m.teller_scan()}
            accept={scannedCode}
            onRead={lookup}
            onDenied={() => refuse(m.teller_camera_denied())}
            onClose={() => setCamera(false)}
          />
        )}
        <Matches
          query={query}
          code={!!scannedCode(text.trim().toUpperCase())}
          matches={matches}
          onPick={onPick}
        />
      </form>
    </Card>
  );
}

function Matches({
  query,
  code,
  matches,
  onPick,
}: {
  query: string;
  code: boolean;
  matches: DeskStudent[];
  onPick: (student: DeskPick) => void;
}) {
  if (query.length < 2 || code) return null;
  if (!matches.length)
    return <output className="text-sm text-muted-foreground">{m.teller_not_found()}</output>;
  return (
    <div className="flex flex-col gap-2">
      <ul className="divide-y rounded-lg border">
        {matches.slice(0, SHOWN).map((student) => (
          <li key={student.accountId}>
            <button
              type="button"
              disabled={student.status === "closed"}
              onClick={() => onPick(student)}
              className="flex min-h-14 w-full items-center gap-3 px-3 py-2 text-left outline-none hover:bg-subtle focus-visible:shadow-focus disabled:opacity-60"
            >
              <Avatar aria-hidden="true" name={student.studentName} size="sm" />
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{student.studentName}</span>
                <Tags items={[student.className]} />
              </span>
              {student.status === "active" ? (
                <span className="text-sm text-muted-foreground tabular">
                  {formatRupiah(student.balance)}
                </span>
              ) : (
                <Tag>{student.status === "closed" ? m.teller_closed() : m.teller_frozen()}</Tag>
              )}
            </button>
          </li>
        ))}
      </ul>
      {matches.length > SHOWN && (
        <p className="text-xs text-muted-foreground">
          {m.withdrawal_search_more({ count: matches.length })}
        </p>
      )}
    </div>
  );
}
