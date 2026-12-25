import type { ReactNode } from "react";

import { WaitingWork, type WaitingTopic } from "~/components/common/waiting-work";

import {
  useGovernanceTopics,
  useMoneyTopics,
  useRecordTopics,
  useSchoolTopics,
} from "./-waiting-topics";

/** What waits for this person on the pages of the unit. `more` adds topics only this place shows. */
export function Waiting({
  unit,
  more,
  empty,
}: {
  unit: string;
  more?: readonly WaitingTopic[];
  empty?: ReactNode;
}) {
  const topics = [
    ...(more ?? []),
    ...useMoneyTopics(),
    ...useSchoolTopics(),
    ...useRecordTopics(),
    ...useGovernanceTopics(),
  ];
  return <WaitingWork unit={unit} topics={topics} empty={empty} />;
}
