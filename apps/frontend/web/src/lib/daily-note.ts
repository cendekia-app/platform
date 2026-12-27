import type { DiaryNote } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";

type Meal = NonNullable<DiaryNote["meal"]>;
type Mood = NonNullable<DiaryNote["mood"]>;

/** How a child ate and felt, in the same words for teachers and guardians. */
export const mealName: Record<Meal, () => string> = {
  all: m.meal_all,
  some: m.meal_some,
  none: m.meal_none,
};
export const moodName: Record<Mood, () => string> = {
  happy: m.mood_happy,
  calm: m.mood_calm,
  upset: m.mood_upset,
};
