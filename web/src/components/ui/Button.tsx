import { cn } from "@/lib/cn";

type Tone = "plain" | "strong" | "danger";
type Size = "normal" | "large";
type ButtonProps = React.ComponentProps<"button"> & { tone?: Tone; size?: Size };

const tones: Record<Tone, string> = {
  plain: "border border-line bg-pane font-medium hover:bg-surface",
  strong: "bg-fill font-medium text-fill-ink hover:opacity-90",
  danger: "border border-line bg-pane font-medium text-red hover:bg-surface",
};

const sizes: Record<Size, string> = {
  normal: "h-9 px-3.5 text-sm",
  large: "h-10 px-5",
};

export function buttonStyle(tone: Tone = "plain", size: Size = "normal"): string {
  return cn("inline-flex min-w-0 items-center justify-center gap-2.5 rounded-lg whitespace-nowrap transition-[background-color,opacity,scale] duration-150 active:scale-[0.97] disabled:pointer-events-none disabled:bg-raised disabled:text-faint", sizes[size], tones[tone]);
}

export function Button({ tone, size, className, type = "button", ...props }: ButtonProps) {
  return <button type={type} className={cn(buttonStyle(tone, size), className)} {...props} />;
}
