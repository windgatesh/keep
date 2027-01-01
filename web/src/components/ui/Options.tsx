import { cn } from "@/lib/cn";

type Option<T extends string> = { id: T; title: string; text?: string; icon?: React.ReactNode };
type OptionsProps<T extends string> = { label: string; value: T; options: Option<T>[]; onChange: (id: T) => void };

export function Options<T extends string>({ label, value, options, onChange }: OptionsProps<T>) {
  return (
    <div role="radiogroup" aria-label={label}>
      {options.map((option) => (
        <label key={option.id} className={cn("flex min-h-[54px] cursor-pointer items-center gap-[15px] border-b border-line py-3 transition-colors duration-150 hover:text-ink", option.id === value ? "text-ink" : "text-soft")}>
          {option.icon}
          <span className="min-w-0 flex-1">
            <b className="block text-[17px] font-semibold">{option.title}</b>
            {option.text && <small className="block text-sm text-soft">{option.text}</small>}
          </span>
          <input
            type="radio"
            name={label}
            checked={option.id === value}
            onChange={() => onChange(option.id)}
            className="size-5 flex-none appearance-none rounded-full shadow-[inset_0_0_0_1.5px_var(--faint)] transition-shadow duration-150 checked:shadow-[inset_0_0_0_6px_var(--fill)]"
          />
        </label>
      ))}
    </div>
  );
}
