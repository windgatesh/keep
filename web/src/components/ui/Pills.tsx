import { cn } from "@/lib/cn";

type PillsProps<T extends string> = { value: T; choices: { id: T; label: string }[]; onChange: (id: T) => void };

export function Pills<T extends string>({ value, choices, onChange }: PillsProps<T>) {
  const current = choices.findIndex((choice) => choice.id === value);

  return (
    <div className="relative grid flex-none auto-cols-fr grid-flow-col rounded-lg bg-surface p-0.5 text-[13px] font-medium">
      <span className="absolute inset-y-0.5 left-0.5 rounded-md bg-raised transition-[translate] duration-300 ease-out" style={{ width: `calc((100% - 4px) / ${choices.length})`, translate: `${current * 100}%` }} />
      {choices.map(({ id, label }) => (
        <button key={id} type="button" aria-pressed={id === value} onClick={() => onChange(id)} className={cn("relative h-7 rounded-md px-2.5 whitespace-nowrap transition-colors duration-150 hover:text-ink", id === value ? "text-ink" : "text-soft")}>
          {label}
        </button>
      ))}
    </div>
  );
}
