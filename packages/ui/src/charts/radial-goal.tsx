import { useReducedMotion } from "motion/react";
import * as motion from "motion/react-m";
import { type CSSProperties, useId } from "react";

import { EASE } from "../lib/motion";
import { type ChartTone, useChartColors } from "./use-chart-colors";

const R = 80;
const ARC = `M ${100 - R} 100 A ${R} ${R} 0 0 1 ${100 + R} 100`;
const LENGTH = Math.PI * R;

/**
 * Half gauge for one goal, drawn as SVG: a thick capsule arc on a neutral track, the percentage set inside the bowl
 * (never on the arc), the optional label under it, and 0 and 100 at the arc ends so the scale is explicit.
 */
export function RadialGoal({
  value,
  tone = "blue",
  height = 200,
  label,
}: {
  value: number;
  tone?: ChartTone;
  height?: number;
  label?: string;
}) {
  const c = useChartColors();
  const reduced = useReducedMotion();
  const id = `goal-${useId().replaceAll(":", "")}`;
  const v = Math.max(0, Math.min(100, value));
  const shown = Math.round(v);
  return (
    <figure
      className="mx-auto max-h-(--h) w-full max-w-72"
      style={{ "--h": `${height}px` } as CSSProperties}
    >
      <svg
        viewBox="0 0 200 122"
        className="w-full"
        role="img"
        aria-label={label ? `${shown}% ${label}` : `${shown}%`}
      >
        <defs>
          <linearGradient id={id} x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stopColor={c[tone]} stopOpacity={0.7} />
            <stop offset="100%" stopColor={c[tone]} />
          </linearGradient>
        </defs>
        <path d={ARC} fill="none" stroke={c.track} strokeWidth={18} strokeLinecap="round" />
        <motion.path
          d={ARC}
          fill="none"
          stroke={`url(#${id})`}
          strokeWidth={18}
          strokeLinecap="round"
          strokeDasharray={LENGTH}
          initial={reduced ? false : { strokeDashoffset: LENGTH }}
          animate={{ strokeDashoffset: LENGTH * (1 - v / 100) }}
          transition={{ duration: 0.9, ease: EASE }}
        />
        <text
          x="100"
          y={label ? 86 : 94}
          textAnchor="middle"
          fill={c.text}
          fontSize="32"
          fontWeight="600"
          className="tracking-tight tabular"
        >
          {shown}%
        </text>
        {label && (
          <text x="100" y="104" textAnchor="middle" fill={c.muted} fontSize="11">
            {label}
          </text>
        )}
        <text x={100 - R} y="120" textAnchor="middle" fill={c.faint} fontSize="10">
          0
        </text>
        <text x={100 + R} y="120" textAnchor="middle" fill={c.faint} fontSize="10">
          100
        </text>
      </svg>
    </figure>
  );
}
