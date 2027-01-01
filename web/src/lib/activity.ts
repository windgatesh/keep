import type { IconName } from "@/components/ui/Icon";
import { formatDayName } from "@/i18n/format";
import type { ActivityEvent } from "@/lib/types";

export const filters = ["all", "entry", "people", "security"] as const;

export type Filter = (typeof filters)[number];

type Look = { filter: Filter; icon: IconName; tone: string };

const plain = "bg-surface text-ink";
const alert = "bg-surface text-red";

const other: Look = { filter: "security", icon: "info", tone: plain };

const looks: Record<string, Look> = {
  "signed-in": { filter: "entry", icon: "entered", tone: plain },
  refused: { filter: "entry", icon: "refused", tone: alert },
  "signed-out": { filter: "entry", icon: "left", tone: plain },
  invited: { filter: "people", icon: "invited", tone: plain },
  joined: { filter: "people", icon: "joined", tone: plain },
  removed: { filter: "people", icon: "removed", tone: plain },
  permissions: { filter: "people", icon: "permissions", tone: plain },
  "role-admin": { filter: "people", icon: "admin", tone: plain },
  "role-member": { filter: "people", icon: "admin", tone: plain },
  "team-created": { filter: "people", icon: "teams", tone: plain },
  "team-deleted": { filter: "people", icon: "teams", tone: plain },
  "team-added": { filter: "people", icon: "teams", tone: plain },
  "team-left": { filter: "people", icon: "removed", tone: plain },
  "team-access": { filter: "people", icon: "permissions", tone: plain },
  reset: { filter: "security", icon: "password", tone: plain },
  connected: { filter: "security", icon: "plugged", tone: plain },
  disconnected: { filter: "security", icon: "unplugged", tone: plain },
  "two-step-on": { filter: "security", icon: "shield", tone: plain },
  "two-step-off": { filter: "security", icon: "unshield", tone: plain },
};

export function lookOf(action: string): Look {
  return looks[action] ?? other;
}

export function byDay(events: ActivityEvent[]): { day: string; events: ActivityEvent[] }[] {
  const days: { day: string; events: ActivityEvent[] }[] = [];

  for (const event of events) {
    const day = formatDayName(event.at);
    const last = days.at(-1);

    if (last?.day === day) {
      last.events.push(event);
      continue;
    }

    days.push({ day, events: [event] });
  }

  return days;
}
