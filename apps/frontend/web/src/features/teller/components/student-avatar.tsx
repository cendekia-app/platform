import { cn } from "@cendekia/ui/lib/utils";

// Rendered from the preview's avatar-art module with synthetic seeds desk-0 to desk-7.
// ToonHead by Johan Melin, CC BY 4.0. Source and attribution are embedded in each SVG.
const portraits = import.meta.glob<string>("./portraits/*.svg", { eager: true, import: "default" });
export function Avatar({
  index,
  size = "md",
  className,
}: {
  index: number;
  size?: "sm" | "md" | "lg";
  className?: string;
}) {
  return (
    <img
      alt=""
      src={portraits["./portraits/student-" + index + ".svg"]}
      className={cn(
        "shrink-0 rounded-full",
        size === "sm" ? "size-6" : size === "lg" ? "size-10" : "size-8",
        className,
      )}
    />
  );
}
