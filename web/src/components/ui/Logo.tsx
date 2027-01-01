import { cn } from "@/lib/cn";

export function Logo({ className }: { className?: string }) {
  return (
    <span className={cn("grid size-10 flex-none place-items-center rounded-[11px] bg-fill text-fill-ink", className)}>
      <svg viewBox="0 0 810 378" className="w-[23px] fill-current" aria-hidden="true">
        <path d="M0 0C40 0 77.7 17.6 113.2 52.9L196.8 136.1C232.3 171.4 275 189 310 189L310 378C275 378 232.3 360.4 196.8 325.1L113.2 241.9C77.7 206.6 40 189 0 189ZM330 0C370 0 407.7 17.6 443.2 52.9L526.8 136.1C562.3 171.4 605 189 640 189L640 378C605 378 562.3 360.4 526.8 325.1L443.2 241.9C407.7 206.6 370 189 330 189ZM696 0L774 0C793.9 0 810 16.1 810 36L810 153C810 172.9 793.9 189 774 189L696 189C676.1 189 660 172.9 660 153L660 36C660 16.1 676.1 0 696 0Z" />
      </svg>
    </span>
  );
}
