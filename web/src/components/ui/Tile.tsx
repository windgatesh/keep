import { cn } from "@/lib/cn";

export function Tile({ className, children }: { className?: string; children: React.ReactNode }) {
  return <span className={cn("grid size-10 flex-none place-items-center rounded-xl", className ?? "bg-surface")}>{children}</span>;
}
