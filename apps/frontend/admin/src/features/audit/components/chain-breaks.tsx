import type { ChainBreak } from "@cendekia/api-client/audit";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { ShieldCheckIcon } from "@heroicons/react/24/outline";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { useDirectory } from "~/lib/directory";
import { useChainBreaks } from "~/lib/use-chain-breaks";

const kinds = {
  hash_mismatch: m.console_break_hash,
  sequence_gap: m.console_break_gap,
  digest_missing: m.console_break_missing,
  digest_mismatch: m.console_break_digest,
};

export function ChainBreaks() {
  const { nameOf } = useDirectory();
  return (
    <RecordList<ChainBreak>
      pages={useChainBreaks()}
      columns={[
        { label: m.console_unit(), main: true },
        { label: m.console_break_found(), width: "w-40", hide: "@xl" },
        { label: m.console_status(), width: "w-32", strong: true },
      ]}
      row={(item) => ({
        key: item.id,
        tone: item.resolved ? undefined : "danger",
        cells: [
          <TwoLine key="unit" title={nameOf(item.unitId)} note={kinds[item.kind]()} />,
          formatDateTime(new Date(item.detectedAt)),
          <Badge key="state" tone={item.resolved ? "success" : "danger"}>
            {item.resolved ? m.console_break_settled() : m.console_break_open()}
          </Badge>,
        ],
      })}
      empty={{
        icon: <ShieldCheckIcon />,
        title: m.console_breaks_none(),
        description: m.console_breaks_none_next(),
      }}
    />
  );
}
