import type { LetterLine } from "@cendekia/api-client/administration";
import { Badge } from "@cendekia/ui/components/badge";

import { stateLabel, stateTone } from "../model/letter";

export const StateBadge = ({ state }: { state: LetterLine["state"] }) => (
  <Badge tone={stateTone[state]}>{stateLabel[state]()}</Badge>
);
