import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Tags } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { QrCodeIcon, UserIcon, WarningCircleIcon } from "@phosphor-icons/react";
import { type ReactNode, type Ref, useImperativeHandle, useRef, useState } from "react";

import { CodeCamera } from "~/components/desk/code-camera";
import { scannedCode } from "~/lib/card-code";

const userIcon = <UserIcon />;
const shown = 8;

type Findable = {
  key: string;
  name: string;
  className: string | null;
  /** Listed, so that the desk knows why nobody can be served. */
  closed?: boolean;
  aside: ReactNode;
};

type FinderProps = {
  /** The search field, for a desk that serves a queue without a click in between. */
  ref?: Ref<Pick<HTMLInputElement, "focus">>;
  pupils: readonly Findable[];
  onPick: (key: string) => void;
  /** Serves the owner of a card, or answers why it cannot. Without it the desk takes names only. */
  onCard?: (code: string) => Promise<string | undefined>;
};

/** Finding a pupil as a card of its own, for a desk that starts with it. */
export const PupilFinder = (props: FinderProps) => (
  <Card>
    <CardHeader icon={userIcon} title={m.teller_student()} />
    <div className="p-5">
      <PupilSearch {...props} />
    </div>
  </Card>
);

/** One field finds a pupil by name or by card; a USB card reader types into the same field. */
export function PupilSearch({
  ref,
  pupils,
  onPick,
  onCard,
  compact = false,
  label = m.teller_find(),
}: FinderProps & {
  label?: string;
  /** Keeps the field and the card button on one line, for a narrow panel. */
  compact?: boolean;
}) {
  const input = useRef<HTMLInputElement>(null);
  useImperativeHandle(ref, () => ({ focus: () => input.current?.focus() }), []);
  const [text, setText] = useState("");
  const [camera, setCamera] = useState(false);
  const [note, setNote] = useState<string>();
  const [reading, setReading] = useState(false);

  const query = text.trim().toLowerCase();
  const matches =
    query.length < 2 || reading
      ? []
      : pupils.filter((one) => `${one.name} ${one.className ?? ""}`.toLowerCase().includes(query));
  const open = matches.filter(({ closed }) => !closed);

  function refuse(message: string) {
    setNote(message);
    setCamera(false);
    input.current?.focus();
  }

  async function lookup(code: string) {
    if (reading || !onCard) return;
    setCamera(false);
    setNote(undefined);
    setReading(true);
    const problem = await onCard(code);
    setReading(false);
    setText("");
    if (problem) refuse(problem);
  }

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        const code = scannedCode(text.trim().toUpperCase());
        if (code) void lookup(code);
        else if (open.length === 1 && open[0]) onPick(open[0].key);
      }}
    >
      <div
        className={cn(
          "flex gap-3",
          compact ? "items-end gap-2" : "flex-col sm:flex-row sm:items-end",
        )}
      >
        <Field label={label} className="min-w-0 flex-1">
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
            variant={compact ? "secondary" : "primary"}
            size={compact ? "icon" : undefined}
            className={cn(compact && "shrink-0 pointer-coarse:size-11")}
            aria-label={m.teller_scan_card()}
            loading={reading}
            onClick={() => {
              setNote(undefined);
              setCamera(true);
            }}
          >
            <QrCodeIcon />
            {!compact && m.teller_scan_card()}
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
          onRead={(code) => void lookup(code)}
          onDenied={() => refuse(m.teller_camera_denied())}
          onClose={() => setCamera(false)}
        />
      )}
      {query.length >= 2 && !scannedCode(text.trim().toUpperCase()) && (
        <Matches matches={matches} onPick={onPick} />
      )}
    </form>
  );
}

function Matches({
  matches,
  onPick,
}: {
  matches: readonly Findable[];
  onPick: (key: string) => void;
}) {
  if (!matches.length)
    return <output className="text-sm text-muted-foreground">{m.teller_not_found()}</output>;
  return (
    <div className="flex flex-col gap-2">
      <ul className="divide-y rounded-lg border">
        {matches.slice(0, shown).map(({ key, name, className, closed, aside }) => (
          <li key={key}>
            <button
              type="button"
              disabled={closed}
              onClick={() => onPick(key)}
              className="flex min-h-14 w-full items-center gap-3 px-3 py-2 text-left outline-none hover:bg-subtle focus-visible:shadow-focus disabled:opacity-60"
            >
              <Avatar aria-hidden="true" name={name} size="sm" />
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{name}</span>
                <Tags items={[className]} />
              </span>
              {aside}
            </button>
          </li>
        ))}
      </ul>
      {matches.length > shown && (
        <p className="text-xs text-muted-foreground">
          {m.withdrawal_search_more({ count: matches.length })}
        </p>
      )}
    </div>
  );
}
