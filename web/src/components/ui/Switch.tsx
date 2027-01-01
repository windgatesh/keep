import { cn } from "@/lib/cn";

type SwitchProps = { label: string; on: boolean; disabled?: boolean; onChange: () => void };

export function Switch({ label, on, disabled, onChange }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      onClick={onChange}
      className={cn("h-[27px] w-[46px] flex-none rounded-full p-[3px] transition-colors duration-200", on ? "bg-fill" : "bg-raised")}
    >
      <span className={cn("block size-[21px] rounded-full transition-[translate,background-color] duration-200", on ? "translate-x-[19px] bg-fill-ink" : "bg-soft")} />
    </button>
  );
}
