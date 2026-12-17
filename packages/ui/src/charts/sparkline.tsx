import * as motion from "motion/react-m";
import { useId } from "react";

import { EASE } from "../lib/motion";

/**
 * Smooth area sparkline. Colour comes from `currentColor`.
 * `fluid` stretches the line to its box; the end dot is then omitted so it does not distort.
 */
export function Sparkline({
  values,
  className,
  width = 96,
  height = 28,
  fluid = false,
}: {
  values: number[];
  className?: string;
  width?: number;
  height?: number;
  fluid?: boolean;
}) {
  const id = useId();
  if (values.length === 0) {
    return (
      <svg
        viewBox={`0 0 ${String(width)} ${String(height)}`}
        width={fluid ? "100%" : width}
        height={height}
        className={className}
        aria-hidden
      />
    );
  }

  const min = Math.min(...values);
  const max = Math.max(...values);
  const denom = Math.max(values.length - 1, 1);
  const pts: [number, number][] =
    values.length === 1
      ? [
          [0, height / 2],
          [width, height / 2],
        ]
      : values.map((v, i) => [
          (i / denom) * width,
          height - 2 - ((v - min) / (max - min || 1)) * (height - 4),
        ]);

  const d = pts.reduce((acc, [x, y], i) => {
    if (i === 0) return `M${String(x)},${String(y)}`;
    const prev = pts[i - 1];
    if (!prev) return acc;
    const [px, py] = prev;
    const cx = (px + x) / 2;
    return `${acc} C${String(cx)},${String(py)} ${String(cx)},${String(y)} ${String(x)},${String(y)}`;
  }, "");
  const lastPoint = pts[pts.length - 1] ?? [width, height / 2];
  const [lx, ly] = lastPoint;

  return (
    <svg
      viewBox={`0 0 ${String(width)} ${String(height)}`}
      width={fluid ? "100%" : width}
      height={height}
      preserveAspectRatio={fluid ? "none" : undefined}
      className={className}
      fill="none"
      aria-hidden
    >
      <defs>
        <linearGradient id={id} x1="0" x2="0" y1="0" y2="1">
          <stop offset="0" stopColor="currentColor" stopOpacity="0.18" />
          <stop offset="1" stopColor="currentColor" stopOpacity="0" />
        </linearGradient>
      </defs>
      <motion.path
        d={`${d} L${String(width)},${String(height)} L0,${String(height)} Z`}
        fill={`url(#${id})`}
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.6, delay: 0.3 }}
      />
      <motion.path
        d={d}
        stroke="currentColor"
        strokeWidth={1.5}
        strokeLinecap="round"
        vectorEffect="non-scaling-stroke"
        initial={{ pathLength: 0 }}
        animate={{ pathLength: 1 }}
        transition={{ duration: 0.9, ease: EASE }}
      />
      {!fluid && (
        <circle
          cx={lx}
          cy={ly}
          r={2.5}
          fill="currentColor"
          stroke="var(--card)"
          strokeWidth={1.5}
        />
      )}
    </svg>
  );
}
