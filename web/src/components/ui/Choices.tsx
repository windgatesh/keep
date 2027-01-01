import { Icon } from "@/components/ui/Icon";
import { cn } from "@/lib/cn";

type Choice<T extends string> = { id: T; title: string; text?: string; icon: React.ReactNode };
type ChoicesProps<T extends string> = { label: string; value: T; choices: Choice<T>[]; onChange: (id: T) => void };

export function Choices<T extends string>({ label, value, choices, onChange }: ChoicesProps<T>) {
  return (
    <div role="radiogroup" aria-label={label} className="grid auto-rows-fr grid-cols-2 gap-3 text-left">
      {choices.map((choice) => {
        const chosen = choice.id === value;

        return (
          <label
            key={choice.id}
            className={cn("relative flex min-w-0 cursor-pointer flex-col justify-between gap-6 rounded-lg border bg-page p-4 transition-colors duration-150 has-focus-visible:outline-[1.5px] has-focus-visible:outline-offset-3 has-focus-visible:outline-soft", chosen ? "border-soft" : "border-line hover:bg-surface")}
          >
            <span className="flex items-center justify-between text-xl">
              {choice.icon}
              <span className={cn("grid size-5 flex-none place-items-center rounded-full text-xs", chosen ? "bg-fill text-fill-ink" : "border border-faint")}>{chosen && <Icon name="check" />}</span>
            </span>
            <span className="min-w-0">
              <b className="block font-semibold">{choice.title}</b>
              {choice.text && <small className="block text-[13px] leading-snug text-soft">{choice.text}</small>}
            </span>
            <input type="radio" name={label} checked={chosen} onChange={() => onChange(choice.id)} className="absolute inset-0 cursor-pointer opacity-0" />
          </label>
        );
      })}
    </div>
  );
}
