import { cn } from "@/lib/cn";

const sizes = { small: "size-7 text-[11px]", normal: "size-9 text-[13px]", large: "size-16 text-xl" };

type AvatarProps = { name: string; size?: keyof typeof sizes };

function initials(name: string): string {
  const words = name.trim().split(/\s+/).slice(0, 2);

  return words.map((word) => word.charAt(0)).join("").toUpperCase();
}

export function Avatar({ name, size = "normal" }: AvatarProps) {
  return (
    <span aria-hidden="true" className={cn("grid flex-none place-items-center rounded-full font-semibold", sizes[size], "bg-raised text-ink")}>
      {initials(name)}
    </span>
  );
}

export function Avatars({ names, shown = 6 }: { names: string[]; shown?: number }) {
  const rest = names.length - shown;

  return (
    <div className="flex -space-x-1" aria-hidden="true">
      {names.slice(0, shown).map((name, index) => (
        <span key={index} className="rounded-full bg-pane ring-2 ring-pane">
          <Avatar name={name} />
        </span>
      ))}
      {rest > 0 && <span className="grid size-9 place-items-center rounded-full bg-raised text-xs font-medium ring-2 ring-pane">+{rest}</span>}
    </div>
  );
}
