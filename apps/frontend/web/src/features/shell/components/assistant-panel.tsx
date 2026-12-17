import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { ArrowUpIcon, ChatCircleIcon, DotsThreeIcon, XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { type KeyboardEvent, type RefObject, useId, useRef } from "react";

import { useRepositories } from "~/providers/repositories";

import type { Conversation } from "../hooks/use-conversation";
import { shellQueryKey } from "../hooks/use-shell";
import { assistantReply } from "../model/assistant-reply";

/**
 * The assistant panel, Kia inside, as in the prototype: the title and its menu, plain suggestions to start from, the
 * person's turn in a grey bubble and Kia's answer as plain text, and the composer at the bottom. Answers come from the
 * adapter's script; a question the script cannot answer gets an honest "not yet". The conversation is held by the
 * shell, so it outlives this panel when the panel moves between the column and the sheet.
 */
export function AssistantPanel(props: { onClose: () => void; conversation: Conversation }) {
  const { onClose, conversation } = props;
  const { turns, draft, setDraft } = conversation;
  const { shell } = useRepositories();
  const script = useQuery({
    queryKey: [...shellQueryKey, "assistant"],
    queryFn: () => shell.getAssistant(),
  });
  const input = useRef<HTMLTextAreaElement>(null);
  const suggestions = script.data?.suggestions ?? [];

  const send = (question: string) => {
    const text = question.trim();
    if (!text) return;
    const answer =
      (script.data && assistantReply(script.data, text)) ?? m.shell_assistant_unknown();
    conversation.add(text, answer);
  };
  const onKey = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      send(draft);
    }
  };
  const restart = () => {
    conversation.restart();
    input.current?.focus();
  };

  return (
    <div className="flex h-full w-full flex-col">
      <header className="flex h-header shrink-0 items-center gap-1 pr-2 pl-4">
        <h2 className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
          {turns[0]?.question ?? m.shell_new_conversation()}
        </h2>
        <Menu>
          <MenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" aria-label={m.shell_conversation_options()}>
              <DotsThreeIcon weight="bold" aria-hidden />
            </Button>
          </MenuTrigger>
          <MenuContent
            align="end"
            className="w-64 max-w-(--radix-dropdown-menu-content-available-width) min-w-0"
          >
            <MenuItem disabled={turns.length === 0} onSelect={restart}>
              {m.shell_new_conversation()}
            </MenuItem>
            <MenuItem onSelect={onClose}>{m.shell_close_panel()}</MenuItem>
          </MenuContent>
        </Menu>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={m.shell_close_assistant()}
          onClick={onClose}
        >
          <XIcon aria-hidden />
        </Button>
      </header>

      <div aria-live="polite" className="min-h-0 flex-1 overflow-y-auto px-4 pt-2 pb-4">
        <div className="flex flex-col gap-6 text-sm leading-relaxed text-prose">
          {turns.length === 0 ? (
            <div className="flex flex-col gap-3 pt-6">
              <p className="text-foreground">{m.shell_assistant_greeting()}</p>
              {script.isSuccess && suggestions.length === 0 && (
                <p className="text-muted-foreground">{m.shell_assistant_empty()}</p>
              )}
              <ul className="flex flex-col">
                {suggestions.map((s) => (
                  <li key={s.prompt}>
                    <button
                      type="button"
                      onClick={() => send(s.prompt)}
                      className="w-full rounded-lg py-1.5 text-left text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:text-foreground focus-visible:underline"
                    >
                      {s.prompt}
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          ) : (
            turns.map((t) => (
              <div key={t.id} ref={scrollIntoView} className="flex flex-col gap-6">
                <p className="ml-auto max-w-xs rounded-2xl bg-muted px-3.5 py-2 text-foreground">
                  {t.question}
                </p>
                <div className="flex flex-col gap-3">
                  <span className="flex items-center gap-1.5 text-xs font-medium text-foreground">
                    <AgentTile />
                    {m.shell_kia()}
                  </span>
                  <p>{t.answer}</p>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      <Composer
        draft={draft}
        onDraft={setDraft}
        onSend={() => send(draft)}
        onKey={onKey}
        input={input}
      />
    </div>
  );
}

/** The message box at the bottom: who answers, the question and the send button. */
function Composer(props: {
  draft: string;
  onDraft: (draft: string) => void;
  onSend: () => void;
  onKey: (e: KeyboardEvent<HTMLTextAreaElement>) => void;
  input: RefObject<HTMLTextAreaElement | null>;
}) {
  const { draft, onDraft, onSend, onKey, input } = props;
  const inputId = useId();
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSend();
      }}
      className="mx-2 mb-2 shrink-0 rounded-2xl bg-card p-2 shadow-control transition-shadow focus-within:shadow-focus"
    >
      <div className="flex flex-wrap items-center gap-1.5">
        <span className="inline-flex items-center gap-1.5 rounded-md bg-subtle py-0.5 pr-2 pl-1 text-xs text-muted-foreground">
          <AgentTile />
          {m.shell_kia()}
        </span>
      </div>
      <label htmlFor={inputId} className="sr-only">
        {m.shell_assistant_message()}
      </label>
      <textarea
        id={inputId}
        ref={input}
        rows={1}
        value={draft}
        onChange={(e) => onDraft(e.target.value)}
        onKeyDown={onKey}
        placeholder={m.shell_assistant_placeholder()}
        className="block field-sizing-content max-h-40 w-full resize-none bg-transparent px-1 py-3 text-sm text-foreground outline-none placeholder:text-faint-foreground"
      />
      <div className="flex items-center">
        <Button
          type="submit"
          variant="primary"
          size="icon-sm"
          pill
          className="ml-auto"
          disabled={!draft.trim()}
          aria-label={m.shell_send()}
        >
          <ArrowUpIcon aria-hidden />
        </Button>
      </div>
    </form>
  );
}

/** Brings the newest turn into view as it is added; in one jump when the person asks for less motion. */
function scrollIntoView(node: HTMLDivElement | null) {
  const still = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
  node?.scrollIntoView?.({ block: "end", behavior: still ? "instant" : "smooth" });
}

function AgentTile() {
  return (
    <span
      aria-hidden
      className="grid size-4 place-items-center rounded-xs bg-primary text-primary-foreground"
    >
      <ChatCircleIcon weight="fill" className="size-2.5" />
    </span>
  );
}
