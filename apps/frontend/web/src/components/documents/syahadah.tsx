import type { Syahadah } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useRef, useState } from "react";

import { errorMessage, isClientError, problemCode } from "~/api/errors";
import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { plainDay } from "~/lib/day-text";

import { PaperPreview, PrintJob } from "./paper";

type Actions = {
  read: (number: string) => Promise<Syahadah>;
  issue?: (review: string, key: string) => Promise<Syahadah>;
  cancel?: (id: string, reason: string, key: string) => Promise<unknown>;
  search?: boolean;
};

function status(p: Syahadah) {
  if (p.number) return p.cancelled ? m.syh_cancelled() : m.syh_valid();
  return p.replacement ? m.syh_replace() : m.syh_issue();
}

function result(p: Syahadah) {
  return m.syh_pass({ subject: p.subject, day: plainDay(p.heldOn), mark: formatNumber(p.mark) });
}

function Certificate({ paper: p }: { paper: Syahadah }) {
  return (
    <article className="doc-sheet doc-a4-landscape doc-font-times text-center wrap-anywhere">
      <header className="doc-kop-rule doc-text-kop pb-3">{p.school}</header>
      <div className="my-auto py-4">
        <h2 className="doc-text-title uppercase">{m.syh_title()}</h2>
        <p>
          {p.number && m.crs_paper_number({ number: p.number })} · {status(p)}
        </p>
        <p className="mt-8">{m.syh_award()}</p>
        <p className="doc-text-name my-3">{p.pupil}</p>
        <p>{result(p)}</p>
      </div>
      <footer className="ml-auto w-1/2">
        <p>{m.syh_issued({ day: plainDay(p.issuedOn) })}</p>
        <p>{m.syh_principal()}</p>
        <p className="mt-12 font-bold">{p.principal}</p>
        <p>{p.staffNumber}</p>
      </footer>
    </article>
  );
}

function usePaper({ read, search }: Actions) {
  const trigger = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [number, setNumber] = useState("");
  const [paper, setPaper] = useState<Syahadah>();
  const [error, setError] = useState<string>();
  const [pending, setPending] = useState(false);
  const [busy, setBusy] = useState(false);
  const [printing, print] = useState(false);
  const [ask, setAsk] = useState<"issue" | "cancel">();
  const request = useRef(0);
  const title = search ? m.syh_search() : m.syh_title();
  function close() {
    request.current++;
    setOpen(false);
    setPaper(undefined);
    setError(undefined);
    setPending(false);
    setBusy(false);
    setNumber("");
    setAsk(undefined);
    print(false);
  }
  async function load(forPrint = false) {
    const current = ++request.current;
    setBusy(true);
    setError(undefined);
    setPaper(undefined);
    try {
      const next = await read(number.trim());
      if (current !== request.current) return;
      setPaper(next);
      setPending(false);
      if (forPrint) {
        if (next.number && next.number === paper?.number && !next.cancelled) print(true);
        else setError(m.syh_changed());
      }
    } catch (err) {
      if (current === request.current)
        setError(
          isClientError(err) && [403, 404].includes(err.status)
            ? m.syh_missing()
            : errorMessage(err),
        );
    } finally {
      if (current === request.current) setBusy(false);
    }
  }
  return {
    trigger,
    open,
    setOpen,
    number,
    setNumber,
    paper,
    setPaper,
    error,
    setError,
    pending,
    setPending,
    busy,
    printing,
    print,
    ask,
    setAsk,
    title,
    close,
    load,
  };
}
type State = ReturnType<typeof usePaper>;
function Summary({ paper }: { paper: Syahadah }) {
  return (
    <div className="flex flex-col gap-3 wrap-anywhere">
      <div className="text-sm">
        <strong>{paper.pupil}</strong>
        <p>{result(paper)}</p>
        <p>
          {paper.school} · {plainDay(paper.issuedOn)}
        </p>
        <p>
          {paper.principal} · {paper.staffNumber}
        </p>
        {paper.reason && <p className="text-destructive-ink">{paper.reason}</p>}
      </div>
      {paper.number && (
        <div className="rounded-lg bg-muted p-3">
          <PaperPreview landscape>
            <Certificate paper={paper} />
          </PaperPreview>
        </div>
      )}
    </div>
  );
}
function Search({ state }: { state: State }) {
  const { title, number, setNumber, setError, setPaper, busy, load } = state;
  return (
    <form
      className="flex gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        void load();
      }}
    >
      <Input
        required
        maxLength={200}
        aria-label={title}
        placeholder="SYH-000001"
        value={number}
        onChange={(event) => {
          setNumber(event.target.value);
          setError(undefined);
          setPaper(undefined);
        }}
        disabled={busy}
        className="min-h-11"
      />
      <Button type="submit" className="min-h-11" disabled={!number.trim() || busy}>
        {m.syh_find()}
      </Button>
    </form>
  );
}
function Commands({ state, actions }: { state: State; actions: Actions }) {
  const { issue, cancel } = actions;
  const { paper, setAsk, printing, load, close, error, pending } = state;
  return (
    <SheetFooter>
      <Button className="min-h-11" variant="ghost" onClick={close}>
        {m.thf_back()}
      </Button>
      {error && (
        <Button className="min-h-11" onClick={() => void load()}>
          {pending ? m.syh_check() : m.syh_retry()}
        </Button>
      )}
      {paper?.review && issue && (
        <Button className="min-h-11" variant="primary" onClick={() => setAsk("issue")}>
          {status(paper)}
        </Button>
      )}
      {paper?.id && !paper.cancelled && cancel && (
        <Button className="min-h-11" onClick={() => setAsk("cancel")}>
          {m.syh_cancel()}
        </Button>
      )}
      {paper?.number && !paper.cancelled && (
        <Button
          className="min-h-11"
          variant="primary"
          disabled={printing}
          onClick={() => void load(true)}
        >
          {m.exm_print()}
        </Button>
      )}
    </SheetFooter>
  );
}
async function cancelResult(send: () => Promise<unknown>) {
  try {
    await send();
  } catch (err) {
    if (!isClientError(err)) return "unknown";
    if (problemCode(err) !== "tahfizh-voided") throw err;
  }
  return "reload";
}

function Confirm({ state, actions }: { state: State; actions: Actions }) {
  const issuing = useRef<Promise<Syahadah> | null>(null);
  const { issue, cancel } = actions;
  const { paper, setAsk, ask, load, setError, setPending, setPaper } = state;
  if (!paper) return null;
  const { review, id } = paper;
  return (
    <>
      {ask === "issue" && review && issue && (
        <AskDialog
          title={status(paper)}
          action={status(paper)}
          about={`${paper.pupil} · ${paper.subject} · ${paper.principal}`}
          send={async () => {
            try {
              issuing.current ??= issue(review, crypto.randomUUID());
              return await issuing.current;
            } catch (err) {
              if (isClientError(err) && err.status !== 409) throw err;
              setAsk(undefined);
              setPaper(undefined);
              setPending(true);
              setError(isClientError(err) ? errorMessage(err) : m.syh_pending());
              return undefined;
            } finally {
              issuing.current = null;
            }
          }}
          onDone={(issued) => {
            setAsk(undefined);
            if (issued) setPaper(issued);
          }}
          onClose={() => setAsk(undefined)}
        />
      )}
      {ask === "cancel" && id && cancel && (
        <ReasonDialog
          title={m.syh_cancel()}
          action={m.syh_cancel()}
          about={m.syh_warn()}
          send={(reason, key) => cancelResult(() => cancel(id, reason, key))}
          onDone={(outcome) => {
            setAsk(undefined);
            if (outcome === "reload") void load();
            else {
              setPaper(undefined);
              setPending(true);
              setError(m.syh_cancel_pending());
            }
          }}
          onClose={() => setAsk(undefined)}
        />
      )}
    </>
  );
}
export function SyahadahButton(actions: Actions) {
  const state = usePaper(actions);
  const { search } = actions;
  const { trigger, setOpen, load, title, open, close, paper, error, busy, printing, print } = state;
  return (
    <>
      <Button
        ref={trigger}
        className="min-h-11 self-start"
        onClick={() => {
          setOpen(true);
          if (!search) void load();
        }}
      >
        {title}
      </Button>
      {open && (
        <Sheet
          open
          onOpenChange={(v) => {
            if (!v) close();
          }}
        >
          <SheetContent
            width="lg"
            onCloseAutoFocus={(event) => {
              event.preventDefault();
              trigger.current?.focus();
            }}
          >
            <SheetHeader>
              <SheetTitle>{paper ? status(paper) : title}</SheetTitle>
              <SheetDescription>
                {paper?.number ?? (paper ? m.syh_number() : m.nav_memorisation())}
              </SheetDescription>
            </SheetHeader>
            <SheetBody>
              {search && <Search state={state} />}
              {paper && <Summary paper={paper} />}
              {error && <p role="alert">{error}</p>}
              {busy && <progress aria-label={title} />}
            </SheetBody>
            <Commands state={state} actions={actions} />
            {printing && paper && (
              <PrintJob onDone={() => print(false)}>
                <Certificate paper={paper} />
              </PrintJob>
            )}
            <Confirm state={state} actions={actions} />
          </SheetContent>
        </Sheet>
      )}
    </>
  );
}
