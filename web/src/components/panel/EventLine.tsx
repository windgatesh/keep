import { Icon } from "@/components/ui/Icon";
import { Tile } from "@/components/ui/Tile";
import { formatAgo, formatHour } from "@/i18n/format";
import { t } from "@/i18n/t";
import { lookOf } from "@/lib/activity";
import type { ActivityEvent } from "@/lib/types";

const detailed = new Set(["signed-in", "refused"]);

export function EventLine({ event, exact }: { event: ActivityEvent; exact?: boolean }) {
  const { icon, tone } = lookOf(event.action);

  return (
    <li className="flex items-center gap-3.5 py-2">
      <Tile className={tone}>
        <Icon name={icon} />
      </Tile>
      <span className="min-w-0 flex-1 text-sm leading-snug">
        <span className="block break-words">{t(`activity.${event.action}`, { actor: event.actor, subject: event.subject })}</span>
        {detailed.has(event.action) && event.subject && <span className="block truncate text-[13px] text-soft">{event.subject}</span>}
      </span>
      <span className="flex-none text-[13px] text-soft tabular-nums">{exact ? formatHour(event.at) : formatAgo(event.at)}</span>
    </li>
  );
}
