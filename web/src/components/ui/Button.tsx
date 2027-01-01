import { cn } from "@/lib/cn";

type ButtonProps = React.ComponentProps<"button"> & { tone?: "plain" | "strong" | "danger"; small?: boolean };

const tones = {
  plain: "bg-surface font-medium hover:bg-raised",
  strong: "bg-fill font-semibold text-fill-ink hover:opacity-90",
  danger: "bg-surface font-medium text-red hover:bg-raised",
};

export function buttonStyle(tone: keyof typeof tones = "plain", small = false): string {
  return cn(
    "inline-flex flex-none items-center justify-center gap-2.5 rounded-full whitespace-nowrap transition-[background-color,opacity] duration-150 disabled:pointer-events-none disabled:opacity-30",
    small ? "h-9 px-4 text-sm" : "h-11 px-5",
    tones[tone],
  );
}

export function Button({ tone, small, className, type = "button", ...props }: ButtonProps) {
  return <button type={type} className={cn(buttonStyle(tone, small), className)} {...props} />;
}
