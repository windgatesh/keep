import { Bars } from "@/components/ui/Bars";
import { formatNumber } from "@/i18n/format";
import type { Point } from "@/lib/overview";
import { niceTop } from "@/lib/scale";

const levels = [1, 0.75, 0.5, 0.25, 0];
const ticks = 6;

export function BarChart({ points }: { points: Point[] }) {
  const highest = Math.max(...points.map((point) => point.value));
  const top = niceTop(highest);
  const every = Math.max(1, Math.ceil(points.length / ticks));

  return (
    <div className="flex flex-1 gap-3 text-xs text-soft tabular-nums">
      <div className="relative mb-7 min-h-56 w-8 flex-none" aria-hidden="true">
        {levels.map((level) => (
          <span key={level} className="absolute right-0 -translate-y-1/2" style={{ top: `${(1 - level) * 100}%` }}>
            {formatNumber(Math.round(top * level))}
          </span>
        ))}
      </div>
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="relative min-h-56 flex-1">
          {levels.map((level) => (
            <span key={level} className="absolute inset-x-0 border-t border-dashed border-line" style={{ top: `${(1 - level) * 100}%` }} />
          ))}
          <div className="absolute inset-x-0 bottom-0" style={{ height: `${(highest / top) * 100}%` }}>
            <Bars points={points} className="h-full" />
          </div>
        </div>
        <div className="flex h-7 items-end" aria-hidden="true">
          {points.map((point, index) => (
            <span key={index} className="flex min-w-0 flex-1 justify-center whitespace-nowrap">
              {index % every === 0 && point.label}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}
