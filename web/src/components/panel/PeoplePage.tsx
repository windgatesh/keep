"use client";

import { useCallback, useEffect, useState } from "react";
import { LuSearch } from "react-icons/lu";
import { InviteForm } from "@/components/panel/InviteForm";
import { Page } from "@/components/panel/Page";
import { PersonRow } from "@/components/panel/PersonRow";
import { Button } from "@/components/ui/Button";
import { Fold } from "@/components/ui/Fold";
import { t, tCount } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { getPeople } from "@/lib/people";
import { useServer } from "@/lib/server-state";
import type { Person } from "@/lib/types";

const filters = ["all", "team", "invited"] as const;

type Filter = (typeof filters)[number];

function matches(person: Person, filter: Filter, search: string): boolean {
  if (filter !== "all" && person.invited !== (filter === "invited")) {
    return false;
  }

  return `${person.name} ${person.email}`.toLowerCase().includes(search.trim().toLowerCase());
}

export function PeoplePage() {
  const { state, refresh } = useServer();
  const [people, setPeople] = useState<Person[] | null>(null);
  const [filter, setFilter] = useState<Filter>("all");
  const [search, setSearch] = useState("");
  const [open, setOpen] = useState("");
  const [inviting, setInviting] = useState(false);

  const load = useCallback(async () => {
    const { status, data } = await getPeople();

    if (status === 401 || status === 403) {
      await refresh();
      return;
    }

    if (data?.people) {
      setPeople(data.people);
    }
  }, [refresh]);

  useEffect(() => {
    void Promise.resolve().then(load);
  }, [load]);

  if (!people || !state?.me) {
    return null;
  }

  const joined = people.filter((person) => !person.invited);
  const devices = joined.reduce((total, person) => total + person.devices.length, 0);
  const shown = people.filter((person) => matches(person, filter, search));

  return (
    <Page
      title={t("people.title")}
      text={`${tCount("people.people", joined.length)}, ${tCount("people.devices", devices)}`}
      action={
        state.accounts && (
          <Button tone={inviting ? "plain" : "strong"} onClick={() => setInviting(!inviting)}>
            {t(inviting ? "common.cancel" : "people.invite")}
          </Button>
        )
      }
    >
      <Fold open={inviting} flush>
        {inviting && <InviteForm owner={state.me.role === "owner"} onInvited={load} />}
      </Fold>
      <div className="mb-2 flex flex-wrap items-center gap-[22px] font-medium">
        {filters.map((name) => (
          <button key={name} type="button" aria-pressed={filter === name} onClick={() => setFilter(name)} className={cn("transition-colors duration-150 hover:text-ink", filter === name ? "text-ink" : "text-faint")}>
            {t(`people.${name}`)}
          </button>
        ))}
        <label className="-order-1 flex h-[42px] w-full items-center gap-2.5 rounded-full bg-surface px-4 text-soft md:order-none md:ml-auto md:h-auto md:w-auto md:bg-transparent md:px-0">
          <LuSearch className="size-[18px] flex-none" aria-hidden="true" />
          <input type="search" placeholder={t("people.search")} aria-label={t("people.search")} value={search} onChange={(event) => setSearch(event.target.value)} className="w-full text-ink outline-none transition-[width] duration-200 md:w-[92px] md:focus:w-[170px]" />
        </label>
      </div>
      {shown.map((person) => (
        <PersonRow key={person.id} person={person} owner={state.me?.role === "owner"} open={open === person.id} onToggle={() => setOpen(open === person.id ? "" : person.id)} onChanged={load} />
      ))}
      {shown.length === 0 && <p className="py-6 text-sm text-soft">{t("people.empty")}</p>}
    </Page>
  );
}
