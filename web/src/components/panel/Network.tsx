import { cn } from "@/lib/cn";

export type NetworkNode = { id: string; icon: React.ReactNode; title?: React.ReactNode; text?: string; weight?: number };

type NetworkProps = { hub: React.ReactNode; nodes: NetworkNode[]; waiting?: boolean; compact?: boolean };

const thickest = 10;
const height = 264;

export function Network({ hub, nodes, waiting, compact }: NetworkProps) {
  const width = compact ? 300 : 440;
  const center = { x: compact ? 56 : 96, y: height / 2 };
  const nodeX = compact ? 270 : 300;
  const bend = (nodeX - center.x) / 2;
  const gap = height / nodes.length;

  return (
    <div className="relative flex-none max-md:[zoom:0.72]" style={{ width, height }}>
      <svg viewBox={`0 0 ${width} ${height}`} className="absolute inset-0 size-full" aria-hidden="true">
        {nodes.map(({ id, weight = 1 }, index) => {
          const y = gap * (index + 0.5);
          const line = `M${center.x} ${center.y}C${center.x + bend} ${center.y} ${nodeX - bend} ${y} ${nodeX} ${y}`;
          const thickness = Math.min(thickest, 2 + weight);

          return (
            <g key={id} fill="none" strokeLinecap="round">
              <path d={line} stroke="var(--raised)" strokeWidth={waiting ? 2 : thickness} strokeDasharray={waiting ? "2 8" : undefined} className={cn(!waiting && "animate-unveil")} />
              {!waiting && <path d={line} pathLength="100" stroke="var(--ink)" strokeWidth={thickness} strokeDasharray="10 90" className="animate-travel" style={{ animationDelay: `${index * -0.9}s` }} />}
            </g>
          );
        })}
      </svg>
      <span className="absolute size-24 -translate-1/2" style={{ left: center.x, top: center.y }}>
        {waiting && <span className="absolute inset-0 animate-wave rounded-[28px] bg-ink" />}
        <span className="relative grid size-full place-items-center rounded-[28px] bg-fill text-fill-ink">{hub}</span>
      </span>
      <ul>
        {nodes.map(({ id, icon, title, text }, index) => (
          <li key={id} className="absolute flex -translate-y-1/2 items-center gap-3" style={{ left: nodeX - 22, top: gap * (index + 0.5) }}>
            <span className={cn("grid size-11 animate-pop place-items-center rounded-xl border bg-surface", waiting ? "border-dashed border-faint" : "border-line")} style={{ animationDelay: `${200 + index * 80}ms` }}>
              {icon}
            </span>
            {(title || text) && (
              <span className="text-sm leading-tight">
                {title && <b className="block text-base font-semibold">{title}</b>}
                <span className="text-soft">{text}</span>
              </span>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}
