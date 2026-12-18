import { AcademicCapIcon, BuildingLibraryIcon } from "@heroicons/react/24/outline";
import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";
import { portraitSpec, type PortraitSpec } from "./avatar-art";

const avatarVariants = cva(
  "relative inline-grid shrink-0 place-items-center overflow-hidden rounded-full bg-primary-soft font-semibold text-foreground ring-hairline select-none",
  {
    variants: {
      size: {
        xs: "size-5 text-xs",
        sm: "size-6 text-xs",
        md: "size-8 text-xs",
        lg: "size-10 text-sm",
        xl: "size-12 text-base",
      },
    },
    defaultVariants: { size: "md" },
  },
);

type AvatarSize = NonNullable<VariantProps<typeof avatarVariants>["size"]>;

type AvatarProps = Omit<ComponentProps<"span">, "children"> &
  VariantProps<typeof avatarVariants> & {
    /** The person's name as the school writes it; screen readers read it in place of the portrait. */
    name: string;
    /** Adds a crisp card-coloured ring, used in overlapping AvatarStack groups. */
    ring?: boolean;
    /** Kept for parity with preview callers. */
    tone?: "neutral" | "brand";
    /** Renders the illustrated portrait by default; pass `"initials"` for a plain monogram disc. */
    variant?: "illustrated" | "initials";
  };

const graphemes = new Intl.Segmenter("id-ID", { granularity: "grapheme" });

/** The first user-perceived character of a word, so a surrogate pair or a combining mark stays whole. */
function firstGrapheme(word: string | undefined): string {
  if (!word) return "";
  return graphemes.segment(word)[Symbol.iterator]().next().value?.segment ?? "";
}

/** Up to two initials: the first letter of the first and the last word. */
function initialsOf(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  const first = firstGrapheme(words[0]);
  const last = words.length > 1 ? firstGrapheme(words.at(-1)) : "";
  return (first + last).toLocaleUpperCase("id-ID");
}

function HairShape({ style, color }: { style: PortraitSpec["hairStyle"]; color: string }) {
  if (style === 1) {
    return (
      <path d="M16 32c0-11 7-18 16-18s16 7 16 18v12c-3-4-7-5-16-5s-13 1-16 5V32z" fill={color} />
    );
  }
  if (style === 2) {
    return (
      <>
        <path d="M18 30c0-10 6-16 14-16s14 6 14 16c-3-5-8-7-14-7s-11 2-14 7z" fill={color} />
        <circle cx="32" cy="14" r="5" fill={color} />
      </>
    );
  }
  if (style === 3) {
    return <path d="M17 31c1-11 7-17 15-17s14 6 15 17c-4-4-8-6-15-6s-11 2-15 6z" fill={color} />;
  }
  return <path d="M18 29c1-9 7-15 14-15s13 6 14 15c-4-5-9-6-14-6s-10 1-14 6z" fill={color} />;
}

function IllustratedPortrait({ seed }: { seed: string }) {
  const spec = portraitSpec(seed);
  return (
    <svg data-slot="avatar-art" viewBox="0 0 64 64" aria-hidden="true" className="size-full">
      <rect width="64" height="64" rx="32" fill={spec.bg} />
      <path d="M12 64c2-11 10-16 20-16s18 5 20 16z" fill={spec.shirt} />
      <path d="M27 46h10v6c0 2.5-2.2 4-5 4s-5-1.5-5-4v-6z" fill={spec.skinShadow} />
      <ellipse cx="32" cy="33" rx="13" ry="14.5" fill={spec.skin} />
      <HairShape style={spec.hairStyle} color={spec.hair} />
      <circle cx="26.5" cy="33" r="1.7" fill="#18181b" />
      <circle cx="37.5" cy="33" r="1.7" fill="#18181b" />
      {spec.hasGlasses && (
        <g fill="none" stroke="#1f2430" strokeWidth="1.5">
          <circle cx="26.5" cy="33" r="3.6" />
          <circle cx="37.5" cy="33" r="3.6" />
          <path d="M30.1 33h3.8" />
        </g>
      )}
      {spec.smile === "open" ? (
        <path
          d="M27.5 39.5c1.3 2.3 7.7 2.3 9 0"
          fill="none"
          stroke="#3b2620"
          strokeWidth="1.8"
          strokeLinecap="round"
        />
      ) : (
        <path
          d="M28 39.5c1.5 1.8 6.5 1.8 8 0"
          fill="none"
          stroke="#3b2620"
          strokeWidth="1.7"
          strokeLinecap="round"
        />
      )}
    </svg>
  );
}

/**
 * Illustrated portrait on a pale brand-blue disc, generated deterministically from the name with zero external image
 * requests. Pass `aria-hidden` when the name is written beside it.
 */
export function Avatar({
  name,
  size,
  ring,
  tone: _tone,
  variant = "illustrated",
  className,
  ...props
}: AvatarProps) {
  const initials = initialsOf(name);
  return (
    <span
      data-slot="avatar"
      className={cn(
        avatarVariants({ size }),
        variant === "initials" && "bg-muted",
        ring && "ring-2 ring-card",
        className,
      )}
      {...props}
    >
      <span aria-hidden="true" className={variant === "illustrated" ? "sr-only" : undefined}>
        {initials}
      </span>
      {variant === "illustrated" ? <IllustratedPortrait seed={name} /> : null}
      <span className="sr-only">{name}</span>
    </span>
  );
}

const orgSizes = {
  xs: "size-5 rounded-md [&_svg]:size-3",
  sm: "size-6 rounded-md [&_svg]:size-3.5",
  md: "size-8 rounded-lg [&_svg]:size-4",
  lg: "size-10 rounded-xl [&_svg]:size-5",
  xl: "size-12 rounded-xl [&_svg]:size-6",
} as const;

type OrgAvatarProps = {
  size?: keyof typeof orgSizes;
  className?: string;
} & ({ name: string; seed?: never } | { seed: string; name?: never });

/**
 * Foundation or institution mark until the school uploads its own logo: a raised white tile with a neutral outline
 * glyph: a library building for a foundation or a cap for a school. The fallback uses the glyph in place of initials.
 * Decorative: the name is always written beside it.
 */
export function OrgAvatar({ name, seed, size = "sm", className }: OrgAvatarProps) {
  const label = name ?? seed ?? "";
  const Glyph = /^yayasan/i.test(label) ? BuildingLibraryIcon : AcademicCapIcon;
  return (
    <span
      aria-hidden="true"
      className={cn(
        "inline-grid shrink-0 place-items-center bg-card text-foreground shadow-raised",
        orgSizes[size],
        className,
      )}
    >
      <Glyph />
    </span>
  );
}

/** Overlapping avatars with an accessible overflow counter when the group exceeds `max`. */
export function AvatarStack({
  names,
  size = "sm",
  max = 4,
}: {
  names: string[];
  size?: AvatarSize;
  max?: number;
}) {
  const shown = names.slice(0, max);
  const rest = names.length - shown.length;
  return (
    <span className="flex -space-x-2">
      {shown.map((n, index) => (
        <Avatar key={`${n}-${String(index)}`} name={n} size={size} ring />
      ))}
      {rest > 0 && (
        <span
          className={cn(
            "inline-grid place-items-center rounded-full bg-muted text-xs font-medium text-muted-foreground ring-2 ring-card",
            avatarVariants({ size }),
          )}
        >
          +{rest}
        </span>
      )}
    </span>
  );
}
