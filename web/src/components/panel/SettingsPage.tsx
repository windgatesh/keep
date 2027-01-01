"use client";

import { useState } from "react";
import { LuBuilding2, LuGlobe, LuInfo, LuUser } from "react-icons/lu";
import { Page } from "@/components/panel/Page";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Field";
import { Fold } from "@/components/ui/Fold";
import { Row } from "@/components/ui/Row";
import { t } from "@/i18n/t";
import { useServer } from "@/lib/server-state";
import { signOut } from "@/lib/session";
import { renameOrganization } from "@/lib/settings";
import { toast } from "@/lib/toast";

export function SettingsPage() {
  const { state, refresh } = useServer();
  const [editing, setEditing] = useState(false);
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);

  if (!state?.me) {
    return null;
  }

  const { address, organization, managed, mode, version, me } = state;

  function edit() {
    setName(organization);
    setEditing(!editing);
  }

  async function save(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    const { status } = await renameOrganization(name);
    setBusy(false);

    if (status === 204) {
      setEditing(false);
      await refresh();
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(address);
      toast(t("common.copied"));
    } catch {
      toast(address);
    }
  }

  async function leave() {
    await signOut();
    await refresh();
  }

  return (
    <Page title={t("settings.title")}>
      {mode === "business" && (
        <Row
          icon={<LuBuilding2 aria-hidden="true" />}
          title={t("settings.company")}
          text={organization}
          action={
            !managed && (
              <Button small onClick={edit}>
                {t(editing ? "common.cancel" : "common.edit")}
              </Button>
            )
          }
        >
          <Fold open={editing}>
            <form onSubmit={save} className="flex gap-2">
              <Input maxLength={64} aria-label={t("settings.company")} value={name} onChange={(event) => setName(event.target.value)} />
              <Button type="submit" tone="strong" disabled={busy || !name.trim()}>
                {t("common.save")}
              </Button>
            </form>
          </Fold>
        </Row>
      )}
      <Row icon={<LuGlobe aria-hidden="true" />} title={t("settings.address")} text={address} action={<Button small onClick={copy}>{t("common.copy")}</Button>} />
      <Row icon={<LuUser aria-hidden="true" />} title={t("settings.account")} text={`${me.name}, ${me.email}`} action={<Button small onClick={leave}>{t("common.signOut")}</Button>} />
      <Row icon={<LuInfo aria-hidden="true" />} title={t("settings.version")} text={version} />
    </Page>
  );
}
