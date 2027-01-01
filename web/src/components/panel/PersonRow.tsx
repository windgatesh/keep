import { Avatar } from "@/components/ui/Avatar";
import { AdminBadge } from "@/components/ui/Badge";
import { permissionIcons } from "@/components/panel/PermissionList";
import { Icon } from "@/components/ui/Icon";
import { SystemIcon } from "@/components/ui/SystemIcon";
import { formatAgo } from "@/i18n/format";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { isRecent, lastSeen } from "@/lib/people";
import type { Person } from "@/lib/types";

const shownIcons = 4;

type PersonRowProps = { person: Person; current: boolean; onChoose: () => void };

function statusOf(person: Person, seen: number): string {
  if (person.invited) {
    return t(person.expires * 1000 < Date.now() ? "people.expired" : "people.waiting");
  }

  return seen ? formatAgo(seen) : t("people.noDevices");
}

export function PersonRow({ person, current, onChoose }: PersonRowProps) {
  const seen = lastSeen(person);

  return (
    <button type="button" aria-pressed={current} onClick={onChoose} className={cn("group flex w-full items-center gap-4 rounded-xl px-3 py-3 text-left -outline-offset-2 transition-colors duration-150 hover:bg-surface", current && "lg:bg-surface")}>
      <span className={cn("relative flex-none", person.invited && "opacity-50")}>
        <Avatar name={person.name} />
        {isRecent(seen) && <span className="absolute -right-0.5 -bottom-0.5 size-3 rounded-full border-2 border-pane bg-green" />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-2">
          <b className="truncate text-sm font-medium">{person.name}</b>
          {person.admin && <AdminBadge />}
          {person.permissions.map((permission) => (
            <Icon key={permission} name={permissionIcons[permission]} className="size-3.5 text-faint" />
          ))}
        </span>
        <span className="block truncate text-[13px] text-soft">{person.email}</span>
      </span>
      <span className="flex w-28 flex-none items-center gap-2.5 max-md:hidden">
        {person.devices.slice(0, shownIcons).map((device) => (
          <SystemIcon key={device.id} system={device.system} className="size-[18px]" />
        ))}
      </span>
      <span className={cn("w-32 flex-none text-right text-[13px] max-md:hidden", person.invited ? "text-ink" : "text-soft")}>{statusOf(person, seen)}</span>
      <Icon name="next" className="size-3.5 text-faint transition-[translate] duration-200 group-hover:translate-x-0.5" />
    </button>
  );
}
