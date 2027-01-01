"use client";

import { useEffect, useState } from "react";
import { ConnectBox } from "@/components/panel/ConnectBox";
import { Page } from "@/components/panel/Page";
import { ProviderBox } from "@/components/panel/ProviderBox";
import { Avatars } from "@/components/ui/Avatar";
import { Box } from "@/components/ui/Box";
import { Icon } from "@/components/ui/Icon";
import { Switch } from "@/components/ui/Switch";
import { Tile } from "@/components/ui/Tile";
import { t, tCount } from "@/i18n/t";
import { getPeople } from "@/lib/people";
import { useServer } from "@/lib/server-state";
import { changeTwoStep } from "@/lib/settings";
import type { Person } from "@/lib/types";

export function SignInPage() {
  const { state, refresh } = useServer();
  const [people, setPeople] = useState<Person[]>([]);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    async function load() {
      const { data } = await getPeople();
      setPeople(data?.people.filter((person) => !person.invited) ?? []);
    }

    void load();
  }, []);

  async function switchTwoStep() {
    setBusy(true);
    await changeTwoStep(!state?.twoStep);
    await refresh();
    setBusy(false);
  }

  function peopleWith(provider: string): Person[] {
    return people.filter((person) => person.provider === provider);
  }

  if (!state) {
    return null;
  }

  const own = peopleWith("");

  return (
    <Page title={t("signIn.title")}>
      <div className="grid grid-cols-[minmax(0,1fr)] stagger gap-4 md:grid-cols-2">
        <Box>
          <div className="flex items-start justify-between">
            <Tile>
              <Icon name="mail" className="size-5" />
            </Tile>
            {state.accounts && <Avatars names={own.map((person) => person.name)} shown={4} />}
          </div>
          <h2 className="mt-5 text-sm font-medium">{t("signIn.accounts")}</h2>
          <p className="text-[13px] text-soft">{state.accounts ? tCount("people.people", own.length) : t("signIn.accountsOff")}</p>
        </Box>
        {state.accounts && (
          <Box>
            <div className="flex items-start justify-between">
              <Tile>
                <Icon name="shield" className="size-5" />
              </Tile>
              <Switch label={t("signIn.twoStep")} on={state.twoStep} disabled={busy} onChange={switchTwoStep} />
            </div>
            <h2 className="mt-5 text-sm font-medium">{t("signIn.twoStep")}</h2>
            <p className="text-[13px] text-soft">{t("signIn.twoStepText")}</p>
          </Box>
        )}
        {state.providers.map((provider) => (
          <ProviderBox key={provider.id} provider={provider} text={state.managed ? t("signIn.managed") : tCount("people.people", peopleWith(provider.name).length)} editable={!state.managed} onChanged={refresh} />
        ))}
        {!state.managed && (
          <div className="md:col-span-2">
            <ConnectBox state={state} onConnected={refresh} />
          </div>
        )}
      </div>
    </Page>
  );
}
