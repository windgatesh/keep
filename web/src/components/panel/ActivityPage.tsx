"use client";

import { useEffect, useState } from "react";
import { EventLine } from "@/components/panel/EventLine";
import { Page } from "@/components/panel/Page";
import { Box } from "@/components/ui/Box";
import { Pills } from "@/components/ui/Pills";
import { SignInBars } from "@/components/ui/SignInBars";
import { t } from "@/i18n/t";
import { byDay, filters, lookOf, type Filter } from "@/lib/activity";
import { getOverview, pointsFor, type SignInHour } from "@/lib/overview";
import { getActivity } from "@/lib/people";
import type { ActivityEvent } from "@/lib/types";

type Loaded = { events: ActivityEvent[]; signIns: SignInHour[] };

export function ActivityPage() {
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [filter, setFilter] = useState<Filter>("all");

  useEffect(() => {
    async function load() {
      const [activity, overview] = await Promise.all([getActivity(), getOverview()]);
      setLoaded({ events: activity.data?.events ?? [], signIns: overview.data?.signIns ?? [] });
    }

    void load();
  }, []);

  if (!loaded) {
    return null;
  }

  const { events, signIns } = loaded;
  const days = byDay(events.filter((event) => filter === "all" || lookOf(event.action).filter === filter));

  return (
    <Page title={t("activity.title")}>
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 lg:grid-cols-[minmax(0,1fr)_360px]">
        {signIns.length > 0 && (
          <Box title={t("activity.chart")} className="lg:sticky lg:top-20 lg:order-2">
            <SignInBars entered={pointsFor(signIns.map(({ hour, entered: count }) => ({ hour, count })), "month")} refused={pointsFor(signIns.map(({ hour, refused: count }) => ({ hour, count })), "month")} className="h-32" />
          </Box>
        )}
        <div className="stagger grid grid-cols-[minmax(0,1fr)] gap-4">
          <div className="flex">
            <Pills value={filter} choices={filters.map((id) => ({ id, label: t(`activity.filters.${id}`) }))} onChange={setFilter} />
          </div>
          {days.map(({ day, events: shown }) => (
            <Box key={day} title={day}>
              <ul className="-my-2">
                {shown.map((event) => (
                  <EventLine key={event.id} event={event} exact />
                ))}
              </ul>
            </Box>
          ))}
          {days.length === 0 && <p className="py-10 text-center text-sm text-soft">{t("activity.empty")}</p>}
        </div>
      </div>
    </Page>
  );
}
