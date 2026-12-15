import { m } from "@cendekia/i18n/messages";

import { AiSparkGradient, AiSparkle } from "./ai-sparkle";

/**
 * Entry to the assistant: a card-coloured pill with a hairline of the Cendekia gradient, a sparkle filled with the
 * same gradient and the label. Quiet at rest; the ring drifts and the sparkle turns on hover.
 */
export function AssistantButton({ onClick }: { onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-label={m.shell_assistant()}
      className="group inline-flex h-9 items-center gap-2 rounded-full ai-ring px-2.5 text-sm font-medium text-foreground shadow-control outline-none focus-visible:ring-2 focus-visible:ring-ring sm:pr-3.5 sm:pl-3"
    >
      <AiSparkGradient />
      <AiSparkle className="size-4.5 shrink-0 transition-transform duration-300 ease-out-quint group-hover:rotate-12 motion-reduce:transition-none" />
      <span className="hidden leading-none whitespace-nowrap sm:inline">{m.shell_assistant()}</span>
    </button>
  );
}
