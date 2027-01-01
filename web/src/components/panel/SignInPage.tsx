"use client";

import { useEffect, useState } from "react";
import { LuMail, LuShieldCheck } from "react-icons/lu";
import { ConnectProvider } from "@/components/panel/ConnectProvider";
import { Page } from "@/components/panel/Page";
import { ProviderRow } from "@/components/panel/ProviderRow";
import { Row } from "@/components/ui/Row";
import { Switch } from "@/components/ui/Switch";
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
      setPeople(data?.people ?? []);
    }

    void load();
  }, []);

  async function switchTwoStep() {
    setBusy(true);
    await changeTwoStep(!state?.twoStep);
    await refresh();
    setBusy(false);
  }

  if (!state) {
    return null;
  }

  return (
    <Page title={t("signIn.title")} text={t("signIn.text")}>
      <Row icon={<LuMail aria-hidden="true" />} title={t("signIn.accounts")} text={t(state.accounts ? "signIn.accountsText" : "signIn.accountsOff")} />
      {state.accounts && (
        <Row icon={<LuShieldCheck aria-hidden="true" />} title={t("signIn.twoStep")} text={t("signIn.twoStepText")} action={<Switch label={t("signIn.twoStep")} on={state.twoStep} disabled={busy} onChange={switchTwoStep} />} />
      )}
      {state.providers.map((provider) => (
        <ProviderRow key={provider.id} provider={provider} text={state.managed ? t("signIn.managed") : tCount("people.people", people.filter((person) => person.provider === provider.name).length)} editable={!state.managed} onChanged={refresh} />
      ))}
      {!state.managed && <ConnectProvider address={state.address} onConnected={refresh} />}
    </Page>
  );
}
