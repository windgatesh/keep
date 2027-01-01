"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { EventLine } from "@/components/panel/EventLine";
import { HoursBox } from "@/components/panel/HoursBox";
import { Network } from "@/components/panel/Network";
import { Page } from "@/components/panel/Page";
import { StartBoxes } from "@/components/panel/StartBoxes";
import { Avatar } from "@/components/ui/Avatar";
import { BarChart } from "@/components/ui/BarChart";
import { Box } from "@/components/ui/Box";
import { Button, buttonStyle } from "@/components/ui/Button";
import { Count } from "@/components/ui/Count";
import { Icon } from "@/components/ui/Icon";
import { Logo } from "@/components/ui/Logo";
import { Pills } from "@/components/ui/Pills";
import { SignInBars } from "@/components/ui/SignInBars";
import { SystemIcon } from "@/components/ui/SystemIcon";
import { formatAgo, formatChange } from "@/i18n/format";
import { t, tCount } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { changeOf, getOverview, pointsFor, ranges, totalOf, type Overview, type Range } from "@/lib/overview";
import { getActivity, getPeople, lastSeen } from "@/lib/people";
import { may } from "@/lib/permissions";
import { useServer } from "@/lib/server-state";
import { countFamilies } from "@/lib/systems";
import { toast } from "@/lib/toast";
import type { ActivityEvent, Person } from "@/lib/types";

const refreshEvery = 30_000;
const daySize = 24 * 3600;
const shownEvents = 4;
const shownDevices = 6;
const shownTiles = 11;
const fewTiles = 9;

type Loaded = { overview: Overview; people: Person[]; events: ActivityEvent[]; at: number };

export function OverviewPage() {
  const { state, refresh } = useServer();
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [range, setRange] = useState<Range>("month");

  const load = useCallback(async () => {
    const [overview, people, activity] = await Promise.all([getOverview(), getPeople(), getActivity()]);

    if (overview.status === 401 || overview.status === 403) {
      await refresh();
      return;
    }

    if (overview.data && people.data) {
      setLoaded({ overview: overview.data, people: people.data.people, events: activity.data?.events ?? [], at: Date.now() / 1000 });
    }
  }, [refresh]);

  useEffect(() => {
    void Promise.resolve().then(load);
    const timer = setInterval(load, refreshEvery);

    return () => clearInterval(timer);
  }, [load]);

  if (!loaded || !state?.me) {
    return null;
  }

  const { overview, people, events, at } = loaded;
  const { address } = state;
  const joined = people.filter((person) => !person.invited);
  const devices = joined.flatMap((person) => person.devices.map((device) => ({ ...device, person: person.name }))).toSorted((first, second) => second.seen - first.seen);

  if (devices.length === 0 && overview.syncs.length === 0) {
    return (
      <Page title={t("overview.title")}>
        <StartBoxes state={state} me={state.me} people={joined.length} />
      </Page>
    );
  }

  const business = state.mode === "business";
  const isActive = (seen: number) => at - seen < daySize;
  const activePeople = joined.filter((person) => isActive(lastSeen(person))).length;
  const active = devices.filter((device) => isActive(device.seen));
  const activeDevices = active.length;
  const syncs = pointsFor(overview.syncs, range);
  const change = changeOf(overview.syncs, range);
  const entered = pointsFor(overview.signIns.map(({ hour, entered: count }) => ({ hour, count })), "month");
  const refused = pointsFor(overview.signIns.map(({ hour, refused: count }) => ({ hour, count })), "month");
  const refusals = totalOf(refused);

  async function copyAddress() {
    await navigator.clipboard.writeText(address);
    toast(t("overview.copied"));
  }

  const actions = (
    <div className="flex flex-none gap-2">
      <Button size="large" className="px-4! max-md:hidden" onClick={copyAddress}>
        <Icon name="copy" className="size-[18px]" />
        {t("overview.copyAddress")}
      </Button>
      {state.accounts && may(state.me, "people") && (
        <Link href="/people" className={cn(buttonStyle("strong", "large"), "px-4!")}>
          <Icon name="add" className="size-4" />
          {t("people.invite")}
        </Link>
      )}
    </div>
  );

  return (
    <Page title={t("overview.title")} action={actions}>
      <div className="stagger grid grid-cols-[minmax(0,1fr)] gap-4 lg:grid-cols-12">
        <Box className="justify-between gap-6 overflow-hidden md:flex-row! md:items-center md:px-8! lg:col-span-8">
          <div className="min-w-0">
            <h2 className="max-w-[6em] text-[40px] text-balance leading-[1.05] font-semibold tracking-[-0.04em]">{tCount("overview.inSync", activeDevices)}</h2>
            <p className="mt-4 max-w-[20em] text-sm text-soft">{t("overview.peopleToday", { count: activePeople, total: joined.length })}</p>
          </div>
          <Network
            hub={<Logo className="w-14" />}
            nodes={countFamilies(activeDevices > 0 ? active : devices).map(({ family, count }) => ({
              id: family,
              icon: <SystemIcon system={family === "apple" ? "macOS" : family} className="size-5" />,
              title: <Count value={count} />,
              text: t(`overview.families.${family}`),
              weight: count,
            }))}
          />
        </Box>
        <Box title={t("overview.activeDevices")} action={<span className="text-sm text-soft tabular-nums">{t("overview.of", { count: activeDevices, total: devices.length })}</span>} className="lg:col-span-4">
          <ul className={cn("grid flex-1 auto-rows-fr gap-2", devices.length > fewTiles ? "grid-cols-4" : "grid-cols-3")}>
            {devices.slice(0, shownTiles).map((device, index) => (
              <li
                key={device.id}
                style={{ animationDelay: `${150 + index * 40}ms` }}
                title={t("overview.on", { name: device.name || t("people.device"), ago: formatAgo(device.seen) })}
                className={cn("relative grid min-h-16 animate-pop place-items-center rounded-xl transition-[background-color] duration-150 hover:bg-raised", isActive(device.seen) ? "bg-surface" : "border border-dashed border-raised opacity-45 grayscale")}
              >
                <SystemIcon system={device.system} className="size-6" />
                {isActive(device.seen) && <span className="absolute top-2 right-2 size-1.5 rounded-full bg-green" />}
              </li>
            ))}
            {devices.length > shownTiles && <li className="grid place-items-center rounded-xl text-sm text-soft">{t("overview.more", { count: devices.length - shownTiles })}</li>}
          </ul>
        </Box>
        <Box className={business ? "lg:col-span-8" : "lg:col-span-12"}>
          <div className="mb-6 flex items-start justify-between gap-4">
            <div>
              <h2 className="text-base font-semibold">{t("overview.syncs")}</h2>
              <p className="mt-1 flex items-baseline gap-2.5 text-[34px] leading-10 font-semibold tracking-[-0.035em] tabular-nums">
                <Count value={totalOf(syncs)} />
                {change !== null && <span className={cn("text-sm font-medium tracking-normal", change < 0 ? "text-red" : "text-green")}>{formatChange(change)}</span>}
              </p>
            </div>
            <Pills value={range} choices={ranges.map((id) => ({ id, label: t(`overview.ranges.${id}`) }))} onChange={setRange} />
          </div>
          <BarChart key={range} points={syncs} />
        </Box>
        {business && (
          <Box title={t("overview.signIns")} action={refusals > 0 && <span className="text-sm text-red">{t("overview.refused", { count: refusals })}</span>} className="lg:col-span-4">
            <SignInBars entered={entered} refused={refused} className="h-16" />
            <ul className="mt-5 -mb-2 border-t border-line pt-3">
              {events.slice(0, shownEvents).map((event) => (
                <EventLine key={event.id} event={event} />
              ))}
            </ul>
          </Box>
        )}
        <HoursBox syncs={overview.syncs} className="lg:col-span-6" />
        <Box title={t("overview.recent")} className="lg:col-span-6">
          <ul className="-my-1.5">
            {devices.slice(0, shownDevices).map((device) => (
              <li key={device.id} className="flex items-center gap-3 py-1.5 text-sm">
                <Avatar name={device.person} size="small" />
                <span className="min-w-0 flex-1 truncate">{device.person}</span>
                <span className="flex min-w-0 flex-1 items-center gap-2.5">
                  <SystemIcon system={device.system} />
                  <span className="truncate">{device.name || t("people.device")}</span>
                </span>
                <span className="w-28 flex-none text-right text-soft">{formatAgo(device.seen)}</span>
              </li>
            ))}
          </ul>
        </Box>
      </div>
    </Page>
  );
}
