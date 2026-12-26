import { Avatar, AvatarStack } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import {
  Menu,
  MenuContent,
  MenuItem,
  MenuSeparator,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { MapPinIcon } from "@heroicons/react/16/solid";
import {
  ArrowLeftIcon,
  BellSlashIcon,
  CheckIcon,
  DocumentIcon,
  EllipsisVerticalIcon,
  LockClosedIcon,
  MagnifyingGlassIcon,
  PaperAirplaneIcon,
  PaperClipIcon,
  PlusIcon,
  XMarkIcon,
} from "@heroicons/react/20/solid";
import { ChatBubbleLeftRightIcon } from "@heroicons/react/24/outline";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";

export type ChatFile = { name: string; size: string };

/** One message. `who` names the author in a group thread; `read` marks mine as seen by the other side. */
export type ChatMsg = {
  id: string;
  me: boolean;
  who?: string;
  day: string;
  at: string;
  x: string;
  read?: boolean;
  files?: ChatFile[];
};

/** One conversation in the rail: a person, or a group topic with its `people`. */
export type ChatThread = {
  id: string;
  title: string;
  sub: string;
  unread: number;
  msgs: ChatMsg[];
  pinned?: boolean;
  muted?: boolean;
  online?: boolean;
  closed?: boolean;
  people?: string[];
};

type Filter = "all" | "unread";
type ThreadPatch = Partial<Pick<ChatThread, "pinned" | "muted" | "unread" | "closed">>;

const clock = (d = new Date()) =>
  `${String(d.getHours()).padStart(2, "0")}.${String(d.getMinutes()).padStart(2, "0")}`;

const sizeOf = (b: number) =>
  b < 1024 * 1024
    ? `${Math.max(1, Math.round(b / 1024))} KB`
    : `${(b / 1024 / 1024).toFixed(1).replace(".", ",")} MB`;

function Ticks({ read }: { read?: boolean }) {
  return (
    <span className="inline-flex">
      <CheckIcon className="size-3.5" aria-hidden />
      {read && <CheckIcon className="-ml-2 size-3.5" aria-hidden />}
      <span className="sr-only">{read ? "Dibaca" : "Terkirim"}</span>
    </span>
  );
}

function mergeStartedThread(all: ChatThread[], t: ChatThread): ChatThread[] {
  const old = all.find((x) => x.id === t.id);
  if (!old) return [t, ...all];
  const existingIds = new Set(old.msgs.map((o) => o.id));
  const merged: ChatThread = {
    ...old,
    unread: 0,
    msgs: [...old.msgs, ...t.msgs.filter((m) => !existingIds.has(m.id))],
  };
  return [merged, ...all.filter((x) => x.id !== t.id)];
}

function appendAndPromoteThread(all: ChatThread[], targetId: string, msg: ChatMsg): ChatThread[] {
  const next = all.map((t) => (t.id === targetId ? { ...t, msgs: [...t.msgs, msg] } : t));
  const updated = next.find((t) => t.id === targetId);
  return updated ? [updated, ...next.filter((t) => t.id !== targetId)] : next;
}

function markMessageRead(all: ChatThread[], targetId: string, msgId: string): ChatThread[] {
  return all.map((t) =>
    t.id === targetId
      ? { ...t, msgs: t.msgs.map((m) => (m.id === msgId ? { ...m, read: true } : m)) }
      : t,
  );
}

function useChatWorkspaceState({
  seed,
  todayLabel,
  replyAs,
  readOnly,
  onSend,
  onThreadUpdate,
}: {
  seed: ChatThread[];
  todayLabel: string;
  replyAs?: string;
  readOnly: boolean;
  onSend?: (threadId: string, msg: ChatMsg) => void;
  onThreadUpdate?: (threadId: string, patch: ThreadPatch) => void;
}) {
  const [threads, setThreads] = useState(seed);
  const [prevSeed, setPrevSeed] = useState(seed);
  if (seed !== prevSeed) {
    setPrevSeed(seed);
    setThreads(seed);
  }

  const [sel, setSel] = useState<string | null>(null);
  const [q, setQ] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [txt, setTxt] = useState("");
  const [files, setFiles] = useState<ChatFile[]>([]);
  const timers = useRef<Set<number>>(new Set());

  useEffect(() => {
    const activeTimers = timers.current;
    return () => {
      activeTimers.forEach((id) => window.clearTimeout(id));
      activeTimers.clear();
    };
  }, []);

  const th = threads.find((t) => t.id === sel);
  const needle = q.trim().toLowerCase();
  const unreadCount = useMemo(
    () => threads.reduce((acc, t) => (t.unread > 0 ? acc + 1 : acc), 0),
    [threads],
  );
  const shown = useMemo(
    () =>
      threads
        .filter((t) => filter === "all" || t.unread > 0)
        .filter(
          (t) =>
            !needle ||
            [t.title, t.sub, ...t.msgs.map((m) => m.x)].join(" ").toLowerCase().includes(needle),
        )
        .toSorted((a, b) => Number(!!b.pinned) - Number(!!a.pinned)),
    [threads, filter, needle],
  );

  const patch = (id: string, p: ThreadPatch) => {
    setThreads((all) => all.map((t) => (t.id === id ? { ...t, ...p } : t)));
    onThreadUpdate?.(id, p);
  };

  const open = (id: string) => {
    setSel(id);
    setTxt("");
    setFiles([]);
    patch(id, { unread: 0 });
  };

  const start = (t: ChatThread) => {
    setThreads((all) => mergeStartedThread(all, t));
    setFilter("all");
    setQ("");
    setSel(t.id);
  };

  const locked = readOnly || !!th?.closed;
  const send = () => {
    const x = txt.trim();
    if ((!x && files.length === 0) || !th || locked) return;
    const id = crypto.randomUUID();
    const msg: ChatMsg = {
      id,
      me: true,
      who: replyAs,
      day: todayLabel,
      at: clock(),
      x,
      files: files.length > 0 ? files : undefined,
    };
    const targetId = th.id;
    setThreads((all) => appendAndPromoteThread(all, targetId, msg));
    onSend?.(targetId, msg);
    setTxt("");
    setFiles([]);
    const timer = window.setTimeout(() => {
      timers.current.delete(timer);
      setThreads((all) => markMessageRead(all, targetId, id));
    }, 2500);
    timers.current.add(timer);
  };

  return {
    th,
    sel,
    setSel,
    q,
    setQ,
    filter,
    setFilter,
    txt,
    setTxt,
    files,
    setFiles,
    unreadCount,
    shown,
    locked,
    patch,
    open,
    start,
    send,
  };
}

/**
 * Full-height chat workspace: conversation list on the left and active thread on the right.
 * Supports search, unread filter, pinned/muted/closed threads, file attachments, read ticks,
 * and day separators.
 */
export function ChatWorkspace({
  label,
  threads: seed,
  readOnly,
  group,
  searchPlaceholder,
  emptyHint,
  newLabel,
  onNew,
  onSend,
  onThreadUpdate,
  compose,
  closable,
  replyAs,
  todayLabel = "Hari ini",
}: {
  label: string;
  threads: ChatThread[];
  readOnly: boolean;
  group?: boolean;
  searchPlaceholder: string;
  emptyHint: string;
  newLabel?: string;
  onNew?: () => void;
  onSend?: (threadId: string, msg: ChatMsg) => void;
  onThreadUpdate?: (threadId: string, patch: ThreadPatch) => void;
  compose?: (start: (t: ChatThread) => void) => ReactNode;
  closable?: boolean;
  replyAs?: string;
  todayLabel?: string;
}) {
  const s = useChatWorkspaceState({ seed, todayLabel, replyAs, readOnly, onSend, onThreadUpdate });

  return (
    <div className="@container absolute inset-0 flex bg-page">
      <ThreadRail
        label={label}
        shown={s.shown}
        selectedId={s.sel}
        hasActiveThread={!!s.th}
        group={group}
        readOnly={readOnly}
        newLabel={newLabel}
        onNew={onNew}
        q={s.q}
        onQueryChange={s.setQ}
        searchPlaceholder={searchPlaceholder}
        filter={s.filter}
        onFilterChange={s.setFilter}
        unreadCount={s.unreadCount}
        todayLabel={todayLabel}
        onOpen={s.open}
      />

      {s.th ? (
        <MessagePane
          thread={s.th}
          group={group}
          readOnly={readOnly}
          closable={closable}
          locked={s.locked}
          txt={s.txt}
          files={s.files}
          onTxtChange={s.setTxt}
          onFilesChange={s.setFiles}
          onBack={() => s.setSel(null)}
          onPatch={(p) => s.patch(s.th!.id, p)}
          onMarkUnread={() => {
            s.patch(s.th!.id, { unread: Math.max(1, s.th!.unread) });
            s.setSel(null);
          }}
          onSend={s.send}
        />
      ) : (
        <EmptyThreadPane
          label={label}
          emptyHint={emptyHint}
          canNew={!!(onNew && !readOnly && newLabel)}
          newLabel={newLabel}
          onNew={onNew}
        />
      )}
      {compose?.(s.start)}
    </div>
  );
}

function EmptyThreadPane({
  label,
  emptyHint,
  canNew,
  newLabel,
  onNew,
}: {
  label: string;
  emptyHint: string;
  canNew: boolean;
  newLabel?: string;
  onNew?: () => void;
}) {
  return (
    <div className="hidden flex-1 flex-col items-center justify-center gap-2 bg-subtle/40 p-8 text-center @3xl:flex">
      <ChatBubbleLeftRightIcon className="size-10 text-faint-foreground" aria-hidden />
      <div className="text-sm font-medium">Pilih {label.toLowerCase()}</div>
      <p className="max-w-xs text-sm text-muted-foreground">{emptyHint}</p>
      {canNew && onNew && newLabel && (
        <Button className="mt-2" onClick={onNew}>
          <PlusIcon aria-hidden />
          {newLabel}
        </Button>
      )}
    </div>
  );
}

function ThreadRail({
  label,
  shown,
  selectedId,
  hasActiveThread,
  group,
  readOnly,
  newLabel,
  onNew,
  q,
  onQueryChange,
  searchPlaceholder,
  filter,
  onFilterChange,
  unreadCount,
  todayLabel,
  onOpen,
}: {
  label: string;
  shown: ChatThread[];
  selectedId: string | null;
  hasActiveThread: boolean;
  group?: boolean;
  readOnly: boolean;
  newLabel?: string;
  onNew?: () => void;
  q: string;
  onQueryChange: (q: string) => void;
  searchPlaceholder: string;
  filter: Filter;
  onFilterChange: (f: Filter) => void;
  unreadCount: number;
  todayLabel: string;
  onOpen: (id: string) => void;
}) {
  return (
    <aside
      aria-label={`Daftar ${label.toLowerCase()}`}
      className={cn(
        "flex min-h-0 w-full flex-col border-border @3xl:flex @3xl:w-80 @3xl:shrink-0 @3xl:border-r @6xl:w-96",
        hasActiveThread && "hidden",
      )}
    >
      <div className="flex flex-col gap-2.5 px-3 pt-3 pb-2">
        <div className="flex items-center gap-2">
          <h1 className="min-w-0 flex-1 truncate px-1 text-base font-semibold tracking-snug">
            {label}
          </h1>
          {onNew && !readOnly && newLabel && (
            <Tooltip content={newLabel}>
              <Button variant="ghost" size="icon-sm" aria-label={newLabel} onClick={onNew}>
                <PlusIcon />
              </Button>
            </Tooltip>
          )}
        </div>
        <div className="relative">
          <MagnifyingGlassIcon
            aria-hidden
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint-foreground"
          />
          <Input
            aria-label={`Cari ${label.toLowerCase()}`}
            placeholder={searchPlaceholder}
            value={q}
            onChange={(e) => onQueryChange(e.target.value)}
            className="pr-9 pl-9"
          />
          {q && (
            <button
              type="button"
              aria-label="Hapus pencarian"
              onClick={() => onQueryChange("")}
              className="absolute top-1/2 right-2.5 grid size-5 -translate-y-1/2 place-items-center rounded-sm text-faint-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
            >
              <XMarkIcon className="size-4" />
            </button>
          )}
        </div>
        <Segmented<Filter>
          label={`Filter ${label.toLowerCase()}`}
          value={filter}
          onChange={onFilterChange}
          fill
          options={[
            { value: "all", label: "Semua" },
            { value: "unread", label: "Belum dibaca", count: unreadCount },
          ]}
        />
      </div>
      <ul className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto px-2 pb-2">
        {shown.map((t) => (
          <ThreadListItem
            key={t.id}
            thread={t}
            selected={selectedId === t.id}
            group={group}
            todayLabel={todayLabel}
            onOpen={() => onOpen(t.id)}
          />
        ))}
        {shown.length === 0 && (
          <li className="px-3 py-10 text-center text-sm text-muted-foreground">
            {filter === "unread" && !q.trim()
              ? "Semua pesan sudah dibaca."
              : "Tidak ada yang cocok dengan pencarian."}
          </li>
        )}
      </ul>
    </aside>
  );
}

function previewText(last: ChatMsg | undefined, group?: boolean): string {
  if (!last) return "";
  const speaker = last.me ? "Anda: " : group && last.who ? `${last.who.split(" ")[0]}: ` : "";
  const content = last.x || (last.files?.[0] ? `Berkas ${last.files[0].name}` : "");
  return `${speaker}${content}`;
}

function ThreadListItem({
  thread: t,
  selected,
  group,
  todayLabel,
  onOpen,
}: {
  thread: ChatThread;
  selected: boolean;
  group?: boolean;
  todayLabel: string;
  onOpen: () => void;
}) {
  const last = t.msgs[t.msgs.length - 1];
  const preview = previewText(last, group);
  const when = last ? (last.day === todayLabel ? last.at : last.day) : null;
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        aria-current={selected || undefined}
        className={cn(
          "flex w-full items-center gap-3 rounded-xl p-2.5 text-left transition outline-none focus-visible:ring-2 focus-visible:ring-ring",
          selected ? "bg-primary-soft" : "hover:bg-subtle",
        )}
      >
        <span className="relative shrink-0">
          <Avatar name={t.title} size="lg" />
          {t.online && (
            <span className="absolute right-0 bottom-0 size-3 rounded-full bg-success ring-2 ring-page">
              <span className="sr-only">Sedang aktif</span>
            </span>
          )}
        </span>
        <span className="min-w-0 flex-1">
          <span className="flex items-center gap-1.5">
            <span
              className={cn(
                "min-w-0 flex-1 truncate text-sm",
                t.unread ? "font-semibold" : "font-medium",
              )}
            >
              {t.title}
            </span>
            <ThreadFlags closed={t.closed} muted={t.muted} />
            {when && (
              <span
                className={cn(
                  "shrink-0 text-xs tabular",
                  t.unread ? "font-medium text-primary-ink" : "text-muted-foreground",
                )}
              >
                {when}
              </span>
            )}
          </span>
          <span className="flex items-center gap-1.5">
            {last?.me && (
              <span className="shrink-0 text-muted-foreground">
                <Ticks read={last.read} />
              </span>
            )}
            <span
              className={cn(
                "min-w-0 flex-1 truncate text-xs",
                t.unread ? "text-foreground" : "text-muted-foreground",
              )}
            >
              {preview}
            </span>
            {t.pinned && (
              <MapPinIcon
                className="size-3.5 shrink-0 text-faint-foreground"
                aria-label="Disematkan"
              />
            )}
            <UnreadCountBadge unread={t.unread} muted={t.muted} />
          </span>
        </span>
      </button>
    </li>
  );
}

function ThreadFlags({ closed, muted }: { closed?: boolean; muted?: boolean }) {
  return (
    <>
      {closed && (
        <LockClosedIcon className="size-3.5 shrink-0 text-faint-foreground" aria-label="Ditutup" />
      )}
      {muted && (
        <BellSlashIcon className="size-3.5 shrink-0 text-faint-foreground" aria-label="Dibisukan" />
      )}
    </>
  );
}

function UnreadCountBadge({ unread, muted }: { unread: number; muted?: boolean }) {
  if (unread <= 0) return null;
  return (
    <span
      className={cn(
        "text-2xs grid h-5 min-w-5 shrink-0 place-items-center rounded-full px-1.5 font-semibold tabular",
        muted ? "bg-subtle text-muted-foreground" : "bg-primary text-primary-foreground",
      )}
      aria-label={`${unread} belum dibaca`}
    >
      {unread}
    </span>
  );
}

function MessagePane({
  thread: th,
  group,
  readOnly,
  closable,
  locked,
  txt,
  files,
  onTxtChange,
  onFilesChange,
  onBack,
  onPatch,
  onMarkUnread,
  onSend,
}: {
  thread: ChatThread;
  group?: boolean;
  readOnly: boolean;
  closable?: boolean;
  locked: boolean;
  txt: string;
  files: ChatFile[];
  onTxtChange: (v: string) => void;
  onFilesChange: (updater: (prev: ChatFile[]) => ChatFile[]) => void;
  onBack: () => void;
  onPatch: (p: ThreadPatch) => void;
  onMarkUnread: () => void;
  onSend: () => void;
}) {
  const pane = useRef<HTMLOListElement>(null);
  const count = th.msgs.length;
  useEffect(() => {
    if (pane.current && (th.id || count >= 0)) {
      pane.current.scrollTop = pane.current.scrollHeight;
    }
  }, [th.id, count]);

  return (
    <section aria-label={th.title} className="flex min-h-0 min-w-0 flex-1 flex-col">
      <ThreadHeader
        thread={th}
        group={group}
        readOnly={readOnly}
        closable={closable}
        onBack={onBack}
        onPatch={onPatch}
        onMarkUnread={onMarkUnread}
      />
      <ol
        ref={pane}
        className="flex min-h-0 flex-1 flex-col overflow-y-auto bg-subtle/40 px-3 py-4 @3xl:px-6"
        aria-live="polite"
        aria-label="Pesan"
      >
        {th.msgs.map((msg, i) => (
          <MessageBubble
            key={msg.id}
            msg={msg}
            prev={th.msgs[i - 1]}
            next={th.msgs[i + 1]}
            threadTitle={th.title}
            group={group}
          />
        ))}
      </ol>
      {locked ? (
        <p className="flex shrink-0 items-center justify-center gap-2 border-t border-border p-4 text-sm text-muted-foreground">
          <LockClosedIcon className="size-4" aria-hidden />
          {readOnly
            ? "Jabatan Anda hanya membaca percakapan ini."
            : "Diskusi ini sudah ditutup untuk balasan."}
        </p>
      ) : (
        <MessageComposer
          txt={txt}
          files={files}
          onTxtChange={onTxtChange}
          onFilesChange={onFilesChange}
          onSend={onSend}
        />
      )}
    </section>
  );
}

function ThreadHeader({
  thread: th,
  group,
  readOnly,
  closable,
  onBack,
  onPatch,
  onMarkUnread,
}: {
  thread: ChatThread;
  group?: boolean;
  readOnly: boolean;
  closable?: boolean;
  onBack: () => void;
  onPatch: (p: ThreadPatch) => void;
  onMarkUnread: () => void;
}) {
  return (
    <header className="flex h-16 shrink-0 items-center gap-3 border-b border-border px-3 @3xl:px-5">
      <Button
        variant="ghost"
        size="icon"
        className="@3xl:hidden"
        aria-label="Kembali ke daftar"
        onClick={onBack}
      >
        <ArrowLeftIcon />
      </Button>
      <span className="relative shrink-0">
        <Avatar name={th.title} />
        {th.online && (
          <span
            className="absolute right-0 bottom-0 size-2.5 rounded-full bg-success ring-2 ring-page"
            aria-hidden
          />
        )}
      </span>
      <div className="min-w-0 flex-1">
        <div className="truncate text-sm font-semibold">{th.title}</div>
        <div className="truncate text-xs text-muted-foreground">
          {th.online ? "Sedang aktif" : th.sub}
        </div>
      </div>
      {group && th.people && (
        <span className="hidden @4xl:block">
          <AvatarStack names={th.people} size="sm" />
        </span>
      )}
      <Menu>
        <MenuTrigger asChild>
          <Button variant="ghost" size="icon" aria-label="Pilihan percakapan">
            <EllipsisVerticalIcon />
          </Button>
        </MenuTrigger>
        <MenuContent align="end">
          <MenuItem onSelect={() => onPatch({ pinned: !th.pinned })}>
            {th.pinned ? "Lepas sematan" : "Sematkan di atas"}
          </MenuItem>
          <MenuItem onSelect={() => onPatch({ muted: !th.muted })}>
            {th.muted ? "Nyalakan notifikasi" : "Bisukan notifikasi"}
          </MenuItem>
          <MenuItem onSelect={onMarkUnread}>Tandai belum dibaca</MenuItem>
          {closable && !readOnly && (
            <>
              <MenuSeparator />
              <MenuItem onSelect={() => onPatch({ closed: !th.closed })}>
                {th.closed ? "Buka lagi untuk balasan" : "Tutup diskusi"}
              </MenuItem>
            </>
          )}
        </MenuContent>
      </Menu>
    </header>
  );
}

function bubbleRunState(msg: ChatMsg, prev?: ChatMsg, next?: ChatMsg) {
  const newDay = !prev || prev.day !== msg.day;
  const sameRun = (other?: ChatMsg) =>
    !!other && other.day === msg.day && other.me === msg.me && other.who === msg.who;
  const firstOfRun = newDay || !sameRun(prev);
  const lastOfRun = !sameRun(next);
  const radius = lastOfRun ? (msg.me ? "rounded-br-md" : "rounded-bl-md") : "";
  return { newDay, firstOfRun, lastOfRun, radius };
}

function MessageBubble({
  msg,
  prev,
  next,
  threadTitle,
  group,
}: {
  msg: ChatMsg;
  prev?: ChatMsg;
  next?: ChatMsg;
  threadTitle: string;
  group?: boolean;
}) {
  const { newDay, firstOfRun, lastOfRun, radius } = bubbleRunState(msg, prev, next);
  const author = group && !msg.me && firstOfRun ? msg.who : undefined;

  return (
    <li
      className={cn(
        "flex flex-col",
        firstOfRun ? "mt-3" : "mt-0.5",
        msg.me ? "items-end" : "items-start",
      )}
    >
      {newDay && (
        <div className="text-2xs mb-3 self-center rounded-full bg-card px-3 py-0.5 font-medium text-muted-foreground shadow-card">
          {msg.day}
        </div>
      )}
      <div className={cn("flex max-w-full items-end gap-2", msg.me && "flex-row-reverse")}>
        {group && !msg.me && <BubbleAvatar visible={lastOfRun} name={msg.who ?? threadTitle} />}
        <BubbleSurface msg={msg} radius={radius} author={author} />
      </div>
    </li>
  );
}

function BubbleSurface({ msg, radius, author }: { msg: ChatMsg; radius: string; author?: string }) {
  return (
    <div
      className={cn(
        "flex max-w-xs flex-col gap-1.5 rounded-2xl px-3.5 py-2 text-sm @3xl:max-w-md @5xl:max-w-lg",
        msg.me ? "bg-primary text-primary-foreground" : "bg-card shadow-card",
        radius,
      )}
    >
      {author && <span className="text-xs font-medium text-primary-ink">{author}</span>}
      <BubbleFiles files={msg.files} me={msg.me} />
      {msg.x && <p className="break-words whitespace-pre-wrap">{msg.x}</p>}
      <span
        className={cn(
          "text-2xs flex items-center justify-end gap-1 tabular",
          msg.me ? "text-primary-foreground/80" : "text-muted-foreground",
        )}
      >
        {msg.at}
        {msg.me && <Ticks read={msg.read} />}
      </span>
    </div>
  );
}

function BubbleAvatar({ visible, name }: { visible: boolean; name: string }) {
  return visible ? <Avatar name={name} size="sm" /> : <span className="w-6 shrink-0" aria-hidden />;
}

function BubbleFiles({ files, me }: { files?: ChatFile[]; me: boolean }) {
  if (!files?.length) return null;
  return (
    <>
      {files.map((f) => (
        <span
          key={f.name}
          className={cn(
            "flex items-center gap-2.5 rounded-lg p-2",
            me ? "bg-primary-foreground/15" : "bg-subtle",
          )}
        >
          <DocumentIcon className="size-5 shrink-0" aria-hidden />
          <span className="min-w-0">
            <span className="block truncate text-sm font-medium">{f.name}</span>
            <span
              className={cn(
                "text-2xs block",
                me ? "text-primary-foreground/80" : "text-muted-foreground",
              )}
            >
              {f.size}
            </span>
          </span>
        </span>
      ))}
    </>
  );
}

function MessageComposer({
  txt,
  files,
  onTxtChange,
  onFilesChange,
  onSend,
}: {
  txt: string;
  files: ChatFile[];
  onTxtChange: (v: string) => void;
  onFilesChange: (updater: (prev: ChatFile[]) => ChatFile[]) => void;
  onSend: () => void;
}) {
  const picker = useRef<HTMLInputElement>(null);
  const box = useRef<HTMLTextAreaElement>(null);

  const handleSubmit = () => {
    onSend();
    box.current?.focus();
  };

  return (
    <form
      className="flex shrink-0 flex-col gap-2 border-t border-border p-3"
      onSubmit={(e) => {
        e.preventDefault();
        handleSubmit();
      }}
    >
      {files.length > 0 && (
        <ul className="flex flex-wrap gap-2" aria-label="Berkas yang akan dikirim">
          {files.map((f) => (
            <li
              key={f.name}
              className="flex items-center gap-2 rounded-lg bg-subtle py-1 pr-1 pl-2.5 text-xs"
            >
              <PaperClipIcon className="size-3.5 text-muted-foreground" aria-hidden />
              <span className="max-w-48 truncate font-medium">{f.name}</span>
              <span className="text-muted-foreground">{f.size}</span>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={`Lepas ${f.name}`}
                onClick={() => onFilesChange((all) => all.filter((x) => x.name !== f.name))}
              >
                <XMarkIcon />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex items-end gap-2">
        <input
          ref={picker}
          type="file"
          multiple
          hidden
          onChange={(e) => {
            const picked = Array.from(e.target.files ?? []).map((f) => ({
              name: f.name,
              size: sizeOf(f.size),
            }));
            onFilesChange((all) => [
              ...all,
              ...picked.filter((p) => !all.some((a) => a.name === p.name)),
            ]);
            e.target.value = "";
          }}
        />
        <Tooltip content="Lampirkan berkas">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-10"
            aria-label="Lampirkan berkas"
            onClick={() => picker.current?.click()}
          >
            <PaperClipIcon />
          </Button>
        </Tooltip>
        <Textarea
          ref={box}
          aria-label="Tulis pesan"
          rows={1}
          className="max-h-32 min-h-10 flex-1"
          value={txt}
          placeholder="Tulis pesan"
          onChange={(e) => onTxtChange(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              handleSubmit();
            }
          }}
        />
        <Button
          type="submit"
          variant="primary"
          size="icon"
          className="size-10"
          aria-label="Kirim pesan"
          disabled={!txt.trim() && files.length === 0}
        >
          <PaperAirplaneIcon />
        </Button>
      </div>
      <span className="text-2xs hidden px-1 text-faint-foreground @3xl:block">
        Enter untuk mengirim, Shift+Enter untuk baris baru
      </span>
    </form>
  );
}
