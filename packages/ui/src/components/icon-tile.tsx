import type { CSSProperties, ReactNode } from "react";

import type { ToneName } from "../lib/tone";
import { cn } from "../lib/utils";

const SIZE = {
  sm: "size-7 rounded-xs [&_svg]:size-4",
  md: "size-9 rounded-sm [&_svg]:size-5",
  lg: "size-11 rounded-md [&_svg]:size-5.5",
};

/**
 * Brand-blue gradient square with a white glyph (the layered primary of the button), for stat cards. Every
 * tile is the same blue; the glyph names the thing. Status stays in badges with words.
 */
export function IconTile({
  tone = "brand",
  size = "md",
  className,
  children,
}: {
  tone?: ToneName | "brand";
  size?: keyof typeof SIZE;
  className?: string;
  children: ReactNode;
}) {
  return (
    <span
      aria-hidden
      style={
        { "--tile": tone === "brand" ? "var(--primary)" : `var(--tone-${tone})` } as CSSProperties
      }
      className={cn(
        "grid shrink-0 place-items-center bg-tone-tile text-white",
        SIZE[size],
        className,
      )}
    >
      {children}
    </span>
  );
}

const GLYPH_SIZE = {
  sm: "size-8 rounded-sm [&_svg]:size-4",
  md: "size-9 rounded-sm [&_svg]:size-4.5",
  lg: "size-12 rounded-md [&_svg]:size-5.5",
};

/**
 * Neutral outline glyph on a raised white rounded square. For records that have no photo: an unknown payer, a
 * sponsor, a fee. Colour stays out of it; the glyph names the thing.
 */
export function GlyphTile({
  size = "md",
  className,
  children,
}: {
  size?: keyof typeof GLYPH_SIZE;
  className?: string;
  children: ReactNode;
}) {
  return (
    <span
      aria-hidden
      className={cn(
        "grid shrink-0 place-items-center bg-card text-muted-foreground shadow-raised",
        GLYPH_SIZE[size],
        className,
      )}
    >
      {children}
    </span>
  );
}
