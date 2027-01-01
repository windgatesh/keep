"use client";

import { useState } from "react";
import { Avatar } from "@/components/ui/Avatar";
import { Icon } from "@/components/ui/Icon";
import { Pills } from "@/components/ui/Pills";
import { SureButton } from "@/components/ui/SureButton";
import { formatNumber } from "@/i18n/format";
import { t } from "@/i18n/t";
import { deleteTeam, removeTeamPerson, setTeamPerson } from "@/lib/teams";
import { toast } from "@/lib/toast";
import type { Access, Person, Team } from "@/lib/types";

const levels = ["use", "edit"] as const;

type TeamDetailProps = { team: Team; source: string; people: Person[]; onChanged: () => Promise<void>; onRemoved: () => Promise<void> };

export function TeamDetail({ team, source, people, onChanged, onRemoved }: TeamDetailProps) {
  const [picking, setPicking] = useState(false);
  const byHand = team.group === "";
  const others = people.filter((person) => !person.invited && !team.people.some((member) => member.id === person.id));

  const stuck = team.people.length > 0 && !team.people.some((member) => member.access === "edit");

  const facts = [
    { icon: "servers" as const, label: t("teams.servers"), value: team.servers },
    { icon: "key" as const, label: t("teams.keys"), value: team.keys },
    { icon: "people" as const, label: t("teams.people"), value: team.people.length },
  ];

  async function save(person: string, access: Access) {
    const { status } = await setTeamPerson(team.id, person, access);

    if (status === 204) {
      await onChanged();
    }
  }

  async function drop(person: string) {
    const { status } = await removeTeamPerson(team.id, person);

    if (status === 204) {
      await onChanged();
    }
  }

  async function remove() {
    const { status } = await deleteTeam(team.id);

    if (status === 204) {
      toast(t("teams.removed", { name: team.name }));
      await onRemoved();
    }
  }

  return (
    <article className="animate-slide overflow-hidden rounded-2xl border border-line bg-pane">
      <div className="px-6 pt-8 pb-6 text-center">
        <span className="inline-grid size-16 place-items-center rounded-[20px] bg-raised">
          <Icon name="teams" className="size-8" />
        </span>
        <h2 className="mt-4 text-[22px] leading-tight font-semibold tracking-[-0.03em] break-words">{team.name}</h2>
        <p className="mt-1 truncate text-sm text-soft">{source}</p>
      </div>
      <dl className="grid grid-cols-3 gap-2 px-5 text-center">
        {facts.map((fact) => (
          <div key={fact.label} className="flex min-w-0 flex-col items-center rounded-xl bg-surface px-2 py-3.5">
            <Icon name={fact.icon} className="size-[22px]" />
            <dd className="mt-2 text-sm font-semibold">{formatNumber(fact.value)}</dd>
            <dt className="order-last text-xs text-soft">{fact.label}</dt>
          </div>
        ))}
      </dl>
      <p className="flex items-center gap-2 px-5 pt-3.5 pb-5 text-[13px] text-soft">
        <Icon name="shield" className="size-4" />
        {t("teams.private")}
      </p>
      <section className="border-t border-line px-5 py-4">
        <div className="mb-1.5 flex min-h-8 items-center justify-between gap-4">
          <h3 className="text-sm font-semibold">{t("teams.people")}</h3>
          {byHand && others.length > 0 && (
            <button type="button" aria-expanded={picking} onClick={() => setPicking(!picking)} className="flex h-8 items-center gap-2 text-[13px] text-soft transition-colors duration-150 hover:text-ink">
              <Icon name={picking ? "check" : "add"} className="size-3.5" />
              {t(picking ? "start.done" : "teams.addPeople")}
            </button>
          )}
        </div>
        {picking && byHand && others.length > 0 && (
          <ul className="mb-2 animate-rise rounded-xl bg-surface p-1.5">
            {others.map((person) => (
              <li key={person.id}>
                <button type="button" onClick={() => save(person.id, "use")} className="flex w-full items-center gap-3 rounded-lg px-2 py-1.5 text-left text-sm transition-colors duration-150 hover:bg-raised">
                  <Avatar name={person.name} size="small" />
                  <span className="min-w-0 flex-1 truncate">{person.name}</span>
                  <Icon name="add" className="size-3.5 text-soft" />
                </button>
              </li>
            ))}
          </ul>
        )}
        {team.people.length === 0 && <p className="py-3 text-sm text-soft">{t(byHand ? "teams.empty" : "teams.emptyGroup")}</p>}
        {stuck && <p className="pb-2 text-[13px] text-soft">{t("teams.noEditor")}</p>}
        <ul className="-mb-1.5">
          {team.people.map((member) => {
            const name = people.find((person) => person.id === member.id)?.name ?? "";

            return (
              <li key={member.id} className="flex items-center gap-3 py-2">
                <Avatar name={name} />
                <span className="min-w-0 flex-1 text-sm leading-snug">
                  <b className="block truncate font-medium">{name}</b>
                  {member.waiting && team.servers > 0 && <span className="block text-[13px] text-soft">{t("teams.waiting")}</span>}
                </span>
                <div role="group" aria-label={t("teams.access", { name })}>
                  <Pills value={member.access} choices={levels.map((id) => ({ id, label: t(`teams.${id}`) }))} onChange={(access) => save(member.id, access)} />
                </div>
                {byHand && (
                  <button type="button" aria-label={t("teams.removeOne", { name })} onClick={() => drop(member.id)} className="-mr-2 grid size-8 flex-none place-items-center rounded-lg text-faint transition-colors duration-150 hover:text-red">
                    <Icon name="close" className="size-3.5" />
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      </section>
      <div className="grid p-4">
        <SureButton label={t("teams.remove")} question={t("teams.removeSure")} onConfirm={remove} />
      </div>
    </article>
  );
}
