"use client";

import { useEffect, useState } from "react";
import { Page } from "@/components/panel/Page";
import { Avatar } from "@/components/ui/Avatar";
import { Row } from "@/components/ui/Row";
import { formatAgo } from "@/i18n/format";
import { t } from "@/i18n/t";
import { getActivity } from "@/lib/people";
import type { ActivityEvent } from "@/lib/types";

const detailed = new Set(["signed-in", "refused"]);

export function ActivityPage() {
  const [events, setEvents] = useState<ActivityEvent[] | null>(null);

  useEffect(() => {
    async function load() {
      const { data } = await getActivity();
      setEvents(data?.events ?? []);
    }

    void load();
  }, []);

  if (!events) {
    return null;
  }

  return (
    <Page title={t("activity.title")}>
      {events.map((event) => (
        <Row
          key={event.id}
          icon={<Avatar name={event.actor} />}
          title={t(`activity.${event.action}`, { actor: event.actor, subject: event.subject })}
          text={detailed.has(event.action) ? event.subject : undefined}
          action={<small className="flex-none text-sm text-soft">{formatAgo(event.at)}</small>}
        />
      ))}
      {events.length === 0 && <p className="text-sm text-soft">{t("activity.empty")}</p>}
    </Page>
  );
}
