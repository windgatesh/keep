"use client";

import { useCallback, useEffect, useState } from "react";
import { InviteForm } from "@/components/panel/InviteForm";
import { Page } from "@/components/panel/Page";
import { PersonDetail } from "@/components/panel/PersonDetail";
import { PersonRow } from "@/components/panel/PersonRow";
import { Button } from "@/components/ui/Button";
import { Icon } from "@/components/ui/Icon";
import { Pills } from "@/components/ui/Pills";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { getActivity, getPeople } from "@/lib/people";
import { may } from "@/lib/permissions";
import { useServer } from "@/lib/server-state";
import type { ActivityEvent, Person } from "@/lib/types";

const inviting = "invite";
const groupNames = ["all", "admins", "invited"] as const;

type Group = (typeof groupNames)[number];

const groups: Record<Group, (person: Person) => boolean> = {
  all: () => true,
  admins: (person) => person.admin,
  invited: (person) => person.invited,
};

function matches(person: Person, search: string): boolean {
  return `${person.name} ${person.email}`.toLowerCase().includes(search.trim().toLowerCase());
}

export function PeoplePage() {
  const { state, refresh } = useServer();
  const [people, setPeople] = useState<Person[] | null>(null);
  const [events, setEvents] = useState<ActivityEvent[]>([]);
  const [search, setSearch] = useState("");
  const [group, setGroup] = useState<Group>("all");
  const [chosen, setChosen] = useState("");

  const load = useCallback(async () => {
    const [list, activity] = await Promise.all([getPeople(), getActivity()]);

    if (list.status === 401 || list.status === 403) {
      await refresh();
      return;
    }

    if (list.data) {
      setPeople(list.data.people);
      setEvents(activity.data?.events ?? []);
    }
  }, [refresh]);

  useEffect(() => {
    void Promise.resolve().then(load);
  }, [load]);

  if (!people || !state?.me) {
    return null;
  }

  const shown = people.filter((person) => groups[group](person) && matches(person, search));
  const person = people.find((candidate) => candidate.id === chosen) ?? people[0];
  const open = chosen === inviting || people.some((candidate) => candidate.id === chosen);
  const choices = groupNames.map((id) => ({ id, label: `${t(`people.groups.${id}`)} ${people.filter(groups[id]).length}` }));

  const action = state.accounts && may(state.me, "people") && (
    <Button tone="strong" size="large" className="px-4!" onClick={() => setChosen(inviting)}>
      <Icon name="add" className="size-4" />
      {t("people.invite")}
    </Button>
  );

  return (
    <Page title={t("people.title")} action={action}>
      <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 lg:grid-cols-[minmax(0,1fr)_420px]">
        <section aria-label={t("people.title")} className={cn("rounded-2xl border border-line bg-pane p-2", open && "max-lg:hidden")}>
          <div className="flex flex-wrap items-center gap-2 p-2 pb-3">
            <label className="flex h-10 min-w-48 flex-1 items-center gap-2.5 rounded-lg bg-surface px-3 text-soft">
              <Icon name="search" className="size-4" />
              <input type="search" placeholder={t("people.search")} aria-label={t("people.searchLabel")} value={search} onChange={(event) => setSearch(event.target.value)} className="w-full min-w-0 text-sm text-ink outline-none" />
            </label>
            <Pills value={group} choices={choices} onChange={setGroup} />
          </div>
          <ul className="stagger">
            {shown.map((entry) => (
              <li key={entry.id}>
                <PersonRow person={entry} current={chosen !== inviting && entry.id === person.id} onChoose={() => setChosen(entry.id)} />
              </li>
            ))}
            {shown.length === 0 && <li className="px-3 py-12 text-center text-sm text-soft">{t("people.empty")}</li>}
          </ul>
        </section>
        <div className={cn("min-w-0 lg:sticky lg:top-20", !open && "max-lg:hidden")}>
          <button type="button" onClick={() => setChosen("")} className="mb-3 flex h-10 items-center gap-2 text-sm text-soft lg:hidden">
            <Icon name="back" className="size-4" />
            {t("people.back")}
          </button>
          {chosen === inviting && <InviteForm onInvited={load} />}
          {chosen !== inviting && <PersonDetail key={person.id} person={person} me={state.me} events={events} onChanged={load} />}
        </div>
      </div>
    </Page>
  );
}
