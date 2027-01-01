import { cn } from "@/lib/cn";

type BoxProps = { title?: string; action?: React.ReactNode; className?: string; children?: React.ReactNode };

export function Box({ title, action, className, children }: BoxProps) {
  return (
    <section className={cn("relative flex min-w-0 flex-col rounded-2xl border border-line bg-pane p-5", className)}>
      {title && (
        <div className="mb-4 flex min-h-6 items-center justify-between gap-4">
          <h2 className="text-base font-semibold">{title}</h2>
          {action}
        </div>
      )}
      {children}
    </section>
  );
}
