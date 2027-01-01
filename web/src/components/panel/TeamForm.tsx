"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Choices } from "@/components/ui/Choices";
import { Field } from "@/components/ui/Field";
import { Icon } from "@/components/ui/Icon";
import { Pills } from "@/components/ui/Pills";
import { t } from "@/i18n/t";
import { createTeam } from "@/lib/teams";
import { toast } from "@/lib/toast";
import type { ProviderChoice } from "@/lib/types";

type Way = "hand" | "group";

type TeamFormProps = { providers: ProviderChoice[]; onCreated: (id: string) => Promise<void> };

export function TeamForm({ providers, onCreated }: TeamFormProps) {
  const [name, setName] = useState("");
  const [way, setWay] = useState<Way>("hand");
  const [group, setGroup] = useState("");
  const [provider, setProvider] = useState(providers[0]?.id ?? "");
  const [busy, setBusy] = useState(false);
  const grouped = way === "group";

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    const { status, data } = await createTeam(name, grouped ? provider : "", grouped ? group : "");
    setBusy(false);

    if (status === 201 && data) {
      toast(t("teams.created", { name: name.trim() }));
      await onCreated(data.id);
    }
  }

  return (
    <form onSubmit={submit} className="grid animate-slide gap-5 rounded-2xl border border-line bg-pane p-6">
      <h2 className="text-xl font-semibold tracking-[-0.025em]">{t("teams.addTitle")}</h2>
      <Field label={t("common.name")} autoFocus maxLength={64} value={name} onChange={(event) => setName(event.target.value)} />
      {providers.length > 0 && (
        <Choices
          label={t("teams.who")}
          value={way}
          onChange={setWay}
          choices={[
            { id: "hand", title: t("teams.byHand"), text: t("teams.byHandText"), icon: <Icon name="people" /> },
            { id: "group", title: t("teams.byGroup"), text: t("teams.byGroupText"), icon: <Icon name="key" /> },
          ]}
        />
      )}
      {grouped && providers.length > 1 && <Pills value={provider} choices={providers.map(({ id, name: label }) => ({ id, label }))} onChange={setProvider} />}
      {grouped && <Field label={t("teams.groupLabel")} value={group} onChange={(event) => setGroup(event.target.value)} />}
      <Button type="submit" tone="strong" size="large" disabled={busy || !name.trim() || (grouped && !group.trim())}>
        {t("teams.create")}
      </Button>
    </form>
  );
}
