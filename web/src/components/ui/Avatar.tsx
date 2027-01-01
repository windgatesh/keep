import { cn } from "@/lib/cn";

function initials(name: string): string {
  const words = name.trim().split(/\s+/).slice(0, 2);

  return words.map((word) => word.charAt(0)).join("").toUpperCase();
}

export function Avatar({ name, className }: { name: string; className?: string }) {
  return <span className={cn("grid size-[42px] flex-none place-items-center rounded-full bg-surface text-sm font-semibold", className)}>{initials(name)}</span>;
}
