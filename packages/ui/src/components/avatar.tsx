import { AcademicCapIcon, BuildingLibraryIcon } from "@heroicons/react/24/outline";
import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

const avatarVariants = cva(
  "inline-grid shrink-0 place-items-center rounded-full bg-muted font-semibold text-foreground select-none",
  {
    variants: {
      size: {
        sm: "size-6 text-xs",
        md: "size-8 text-xs",
        lg: "size-10 text-sm",
      },
    },
    defaultVariants: { size: "md" },
  },
);

type AvatarProps = Omit<ComponentProps<"span">, "children"> &
  VariantProps<typeof avatarVariants> & {
    /** The person's name as the school writes it; screen readers read it in place of the initials. */
    name: string;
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

/** A person's initials on a neutral disc; no photos are loaded. Pass `aria-hidden` when the name is written beside it. */
export function Avatar({ name, size, className, ...props }: AvatarProps) {
  return (
    <span data-slot="avatar" className={cn(avatarVariants({ size, className }))} {...props}>
      <span aria-hidden="true">{initialsOf(name)}</span>
      <span className="sr-only">{name}</span>
    </span>
  );
}

const orgSizes = {
  sm: "size-6 rounded-md [&_svg]:size-3.5",
  md: "size-8 rounded-lg [&_svg]:size-4",
  xl: "size-12 rounded-xl [&_svg]:size-6",
} as const;

/**
 * Foundation or institution mark until the school uploads its own logo: a raised white tile with a neutral outline
 * glyph: a library building for a foundation or a cap for a school. The fallback uses the glyph in place of initials.
 * Decorative: the name is always written beside it.
 */
export function OrgAvatar({
  name,
  size = "sm",
  className,
}: {
  name: string;
  size?: keyof typeof orgSizes;
  className?: string;
}) {
  const Glyph = /^yayasan/i.test(name) ? BuildingLibraryIcon : AcademicCapIcon;
  return (
    <span
      aria-hidden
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
  size?: "sm" | "md" | "lg";
  max?: number;
}) {
  const shown = names.slice(0, max);
  const rest = names.length - shown.length;
  return (
    <span className="flex -space-x-2">
      {shown.map((n, index) => (
        <Avatar key={`${n}-${String(index)}`} name={n} size={size} className="ring-2 ring-card" />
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
