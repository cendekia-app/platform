import type { ChartTone } from "@cendekia/ui/charts/use-chart-colors";

/** One colour per jenjang, as the prototype set them, so a level keeps its colour on every chart of the page. */
const BY_LEVEL: Record<string, ChartTone> = { SD: "blue", SMP: "teal", TK: "amber", SMA: "ink" };

export const toneOfLevel = (level: string): ChartTone => BY_LEVEL[level.toUpperCase()] ?? "pale";
