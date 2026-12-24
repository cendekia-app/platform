import type { JuzState } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Progress } from "@cendekia/ui/components/progress";

import { juzInWords, sharePercent } from "~/lib/memorisation";

/** How much of each juz is memorised: thirty small bars, and the same in words below them (0061 UX-002). */
export function JuzMap({ juz }: { juz: readonly JuzState[] }) {
  const { done, partial } = juzInWords(juz);
  return (
    <div className="flex flex-col gap-3">
      <ol className="grid grid-cols-10 gap-x-1.5 gap-y-3">
        {juz.map((state) => (
          <li key={state.juz} className="flex flex-col gap-1 text-center">
            <span className="text-xs text-muted-foreground tabular">{formatNumber(state.juz)}</span>
            <Progress
              value={sharePercent(state)}
              tone={state.memorised === state.size ? "success" : "primary"}
              aria-label={m.hafalan_juz_number({ number: formatNumber(state.juz) })}
            />
          </li>
        ))}
      </ol>
      {(done || partial) && (
        <p className="text-sm text-muted-foreground tabular">
          {done && <span className="block">{m.hafalan_done({ list: done })}</span>}
          {partial && <span className="block">{m.hafalan_partial({ list: partial })}</span>}
        </p>
      )}
    </div>
  );
}
