"use client";

import { useState } from "react";
import { PermissionList } from "@/components/panel/PermissionList";
import { Avatar } from "@/components/ui/Avatar";
import { AdminBadge } from "@/components/ui/Badge";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Icon } from "@/components/ui/Icon";
import { SureButton } from "@/components/ui/SureButton";
import { SystemIcon } from "@/components/ui/SystemIcon";
import { Tile } from "@/components/ui/Tile";
import { formatAgo, formatNumber } from "@/i18n/format";
import { t } from "@/i18n/t";
import { lookOf } from "@/lib/activity";
import { cn } from "@/lib/cn";
import { cancelInvite, lastSeen, removePerson, renewInvite, resetPassword, signOutDevice } from "@/lib/people";
import { toast } from "@/lib/toast";
import type { ActivityEvent, Device, Me, Person } from "@/lib/types";

const shownEvents = 5;

type PersonDetailProps = { person: Person; me: Me; events: ActivityEvent[]; onChanged: () => Promise<void> };

export function PersonDetail({ person, me, events, onChanged }: PersonDetailProps) {
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);
  const seen = lastSeen(person);
  const own = events.filter((event) => [event.actor, event.subject].some((name) => name === person.name || name === person.email)).slice(0, shownEvents);

  const facts = [
    { icon: "devices" as const, label: t("people.devicesTitle"), value: formatNumber(person.devices.length) },
    { icon: "activity" as const, label: t("people.lastSeen"), value: seen ? formatAgo(seen) : t("overview.never") },
    { icon: person.provider ? ("key" as const) : ("mail" as const), label: t("people.way"), value: person.provider || t("people.email") },
  ];

  async function createLink() {
    setBusy(true);
    const { status, data } = await (person.invited ? renewInvite(person.id) : resetPassword(person.id));
    setBusy(false);

    if (status === 201 && data) {
      setLink(data.link);
      await onChanged();
    }
  }

  async function remove() {
    const { status } = await (person.invited ? cancelInvite(person.id) : removePerson(person.id));

    if (status === 204) {
      toast(t("people.removed", { name: person.name }));
      await onChanged();
    }
  }

  async function signOutOne(device: Device) {
    const { status } = await signOutDevice(device.id);

    if (status === 204) {
      toast(t("people.signedOut", { name: device.name || t("people.device") }));
      await onChanged();
    }
  }

  return (
    <article className="animate-slide overflow-hidden rounded-2xl border border-line bg-pane">
      <div className="px-6 pt-8 pb-6 text-center">
        <span className="inline-grid">
          <Avatar name={person.name} size="large" />
        </span>
        <h2 className="mt-4 text-[22px] leading-tight font-semibold tracking-[-0.03em] break-words">{person.name}</h2>
        <p className="mt-1 truncate text-sm text-soft">{person.email}</p>
        {person.admin && <AdminBadge className="mt-3" />}
      </div>
      <dl className="grid grid-cols-3 gap-2 px-5 pb-5 text-center">
        {facts.map((fact) => (
          <div key={fact.label} className="flex min-w-0 flex-col items-center rounded-xl bg-surface px-2 py-3.5">
            <Icon name={fact.icon} className="size-[22px]" />
            <dd className="mt-2 max-w-full truncate text-sm font-semibold first-letter:uppercase">{fact.value}</dd>
            <dt className="order-last max-w-full truncate text-xs text-soft">{fact.label}</dt>
          </div>
        ))}
      </dl>
      {!person.invited && <PermissionList person={person} me={me} onChanged={onChanged} />}
      {link && (
        <div className="grid animate-rise grid-cols-[minmax(0,1fr)] gap-3 border-b border-line p-5">
          <p className="text-sm text-soft">{t(person.invited ? "people.send" : "people.sendReset", { name: person.name })}</p>
          <CopyLine text={link} strong />
        </div>
      )}
      {person.devices.length > 0 && (
        <section className="border-b border-line px-5 py-4">
          <h3 className="mb-1.5 text-sm font-semibold">{t("people.devicesTitle")}</h3>
          <ul className="-mb-1.5">
            {person.devices.map((device) => (
              <li key={device.id} className="flex items-center gap-3.5 py-2">
                <Tile>
                  <SystemIcon system={device.system} className="size-5" />
                </Tile>
                <span className="min-w-0 flex-1 text-sm leading-snug">
                  <b className="block truncate font-medium">{device.name || t("people.device")}</b>
                  <span className="block truncate text-[13px] text-soft">{[device.system, formatAgo(device.seen)].filter(Boolean).join(", ")}</span>
                </span>
                {(person.managed || person.id === me.id) && (
                  <button type="button" onClick={() => signOutOne(device)} className="flex-none text-[13px] text-soft transition-colors duration-150 hover:text-red">
                    {t("common.signOut")}
                  </button>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}
      {own.length > 0 && (
        <section className="px-5 py-4">
          <h3 className="mb-1.5 text-sm font-semibold">{t("people.activityTitle")}</h3>
          <ul className="-mb-1.5">
            {own.map((event) => (
              <li key={event.id} className="flex items-center gap-3 py-1.5 text-sm">
                <Icon name={lookOf(event.action).icon} className={cn("size-7 flex-none rounded-lg p-1.5", lookOf(event.action).tone)} />
                <span className="min-w-0 flex-1 truncate">{t(`activity.${event.action}`, { actor: event.actor, subject: event.subject })}</span>
                <span className="flex-none text-[13px] text-soft">{formatAgo(event.at)}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {person.managed && (
        <div className="flex flex-wrap gap-2 p-4 *:flex-auto">
          {person.provider === "" && (
            <Button tone={person.invited ? "strong" : "plain"} disabled={busy} onClick={createLink}>
              {t(person.invited ? "people.newLink" : "people.reset")}
            </Button>
          )}
          <SureButton label={t(person.invited ? "people.cancelInvite" : "people.remove")} question={t(person.invited ? "common.sure" : "people.removeSure")} onConfirm={remove} />
        </div>
      )}
    </article>
  );
}
