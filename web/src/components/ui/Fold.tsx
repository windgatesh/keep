import { cn } from "@/lib/cn";

type FoldProps = { open: boolean; flush?: boolean; children: React.ReactNode };

export function Fold({ open, flush, children }: FoldProps) {
  return (
    <div className={cn("grid transition-[grid-template-rows] duration-300 ease-out", open ? "grid-rows-[1fr]" : "grid-rows-[0fr]")}>
      <div className={cn("-mx-1 min-h-0 overflow-hidden px-1 transition-[visibility] duration-300", open ? "visible" : "invisible")} inert={!open}>
        <div className={cn("grid grid-cols-[minmax(0,1fr)] gap-3 pt-1 pb-6", !flush && "md:pl-[58px]")}>{children}</div>
      </div>
    </div>
  );
}
