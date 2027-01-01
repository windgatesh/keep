"use client";

import { useCallback, useEffect, useState } from "react";
import { Page } from "@/components/panel/Page";
import { TeamDetail } from "@/components/panel/TeamDetail";
import { TeamForm } from "@/components/panel/TeamForm";
import { Avatars } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { Icon } from "@/components/ui/Icon";
import { Tile } from "@/components/ui/Tile";
import { t, tCount } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { getPeople } from "@/lib/people";
import { useServer } from "@/lib/server-state";
import { getTeams } from "@/lib/teams";
import type { Person, Team } from "@/lib/types";

const adding = "new";

export function TeamsPage() {
  const { state, refresh } = useServer();
  const [people, setPeople] = useState<Person[]>([]);
  const [teams, setTeams] = useState<Team[] | null>(null);
  const [chosen, setChosen] = useState("");

  const load = useCallback(async () => {
    const [list, everyone] = await Promise.all([getTeams(), getPeople()]);

    if (list.status === 401 || list.status === 403) {
      await refresh();
      return;
    }

    if (list.data) {
      setPeople(everyone.data?.people ?? []);
      setTeams(list.data.teams);
    }
  }, [refresh]);

  useEffect(() => {
    void Promise.resolve().then(load);
  }, [load]);

  if (!teams || !state) {
    return null;
  }

  const team = teams.find((candidate) => candidate.id === chosen) ?? teams[0];
  const open = chosen === adding || teams.some((candidate) => candidate.id === chosen);
  const current = chosen === adding ? "" : team?.id;
  const nameOf = (id: string) => people.find((person) => person.id === id)?.name ?? "";
  const sourceOf = (entry: Team) => (entry.group ? t("teams.group", { provider: state.providers.find((provider) => provider.id === entry.provider)?.name ?? entry.provider, group: entry.group }) : t("teams.picked"));

  async function created(id: string) {
    await load();
    setChosen(id);
  }

  async function removed() {
    setChosen("");
    await load();
  }

  const action = (
    <Button tone="strong" size="large" className="px-4!" onClick={() => setChosen(adding)}>
      <Icon name="add" className="size-4" />
      {t("teams.add")}
    </Button>
  );

  return (
    <Page title={t("teams.title")} action={action}>
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 lg:grid-cols-[minmax(0,1fr)_420px]">
        <ul aria-label={t("teams.title")} className={cn("stagger rounded-2xl border border-line bg-pane p-2", open && "max-lg:hidden")}>
          {teams.map((entry) => (
            <li key={entry.id}>
              <button
                type="button"
                aria-pressed={entry.id === current}
                onClick={() => setChosen(entry.id)}
                className={cn("group flex w-full items-center gap-4 rounded-xl px-3 py-3.5 text-left -outline-offset-2 transition-colors duration-150 hover:bg-surface", entry.id === current && "lg:bg-surface")}
              >
                <Tile className="bg-raised">
                  <Icon name="teams" />
                </Tile>
                <span className="min-w-0 flex-1">
                  <b className="block truncate text-sm font-medium">{entry.name}</b>
                  <span className="block truncate text-[13px] text-soft">{sourceOf(entry)}</span>
                </span>
                <span className="w-44 flex-none max-md:hidden">
                  <Avatars names={entry.people.map((member) => nameOf(member.id))} shown={4} />
                </span>
                <span className="w-24 flex-none text-right text-[13px] text-soft">{tCount("teams.counts.servers", entry.servers)}</span>
                <Icon name="next" className="size-3.5 text-faint transition-[translate] duration-200 group-hover:translate-x-0.5" />
              </button>
            </li>
          ))}
          {teams.length === 0 && <li className="px-3 py-12 text-center text-sm text-soft">{t("teams.none")}</li>}
        </ul>
        <div className={cn("min-w-0 lg:sticky lg:top-20", !open && "max-lg:hidden")}>
          <button type="button" onClick={() => setChosen("")} className="mb-3 flex h-10 items-center gap-2 text-sm text-soft lg:hidden">
            <Icon name="back" className="size-4" />
            {t("teams.back")}
          </button>
          {chosen === adding && <TeamForm providers={state.providers} onCreated={created} />}
          {chosen !== adding && team && <TeamDetail key={team.id} team={team} source={sourceOf(team)} people={people} onChanged={load} onRemoved={removed} />}
        </div>
      </div>
    </Page>
  );
}
