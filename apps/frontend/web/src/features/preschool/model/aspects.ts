import type { AspectCounts, ObservationText, ObservedPupil } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";

export type Aspect = keyof AspectCounts;

/** The six aspects of a child's development, in the order of Permendikdasmen 10/2025. */
export const aspects: readonly { key: Aspect; name: () => string; short: () => string }[] = [
  { key: "religion", name: m.aspect_religion, short: m.aspect_religion_short },
  { key: "pancasila", name: m.aspect_pancasila, short: m.aspect_pancasila_short },
  { key: "motor", name: m.aspect_motor, short: m.aspect_motor_short },
  { key: "cognitive", name: m.aspect_cognitive, short: m.aspect_cognitive },
  { key: "language", name: m.aspect_language, short: m.aspect_language },
  { key: "social", name: m.aspect_social, short: m.aspect_social_short },
];

export const aspectNames = (picked: ObservationText["aspects"]) =>
  aspects.filter(({ key }) => picked.includes(key)).map(({ name }) => name());

const total = ({ counts }: ObservedPupil) => aspects.reduce((sum, { key }) => sum + counts[key], 0);

/** The aspects nobody observed for this child yet. */
export const missingAspects = ({ counts }: ObservedPupil) =>
  aspects.filter(({ key }) => counts[key] === 0);

/** The children with the fewest observations first, so an overlooked child stands out. */
export const overlookedFirst = (pupils: readonly ObservedPupil[]) =>
  pupils.toSorted((a, b) => total(a) - total(b));
