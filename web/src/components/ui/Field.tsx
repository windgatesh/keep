import { cn } from "@/lib/cn";

type InputProps = React.ComponentProps<"input"> & { large?: boolean };
type FieldProps = InputProps & { label: string };

export function Input({ large, className, ...props }: InputProps) {
  return (
    <input
      spellCheck={false}
      className={cn(
        "w-full min-w-0 rounded-full bg-surface px-5 outline-none focus:shadow-[inset_0_0_0_1.5px_var(--faint)]",
        large ? "h-[54px] px-6 font-mono text-[19px] tracking-[0.1em]" : "h-11",
        className,
      )}
      {...props}
    />
  );
}

export function Field({ label, ...props }: FieldProps) {
  return (
    <label className="block min-w-0">
      <span className="block pb-[7px] pl-0.5 text-sm text-soft">{label}</span>
      <Input {...props} />
    </label>
  );
}
