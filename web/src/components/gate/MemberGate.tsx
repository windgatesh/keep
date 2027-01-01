"use client";

import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { t } from "@/i18n/t";
import { placeName, useServer } from "@/lib/server-state";
import { signOut } from "@/lib/session";
import type { ServerState } from "@/lib/types";

export function MemberGate({ state }: { state: ServerState }) {
  const { refresh } = useServer();

  async function leave() {
    await signOut();
    await refresh();
  }

  return (
    <Gate place={placeName(state)} title={t("member.title")} text={t("member.text")} footer={<Button onClick={leave}>{t("common.signOut")}</Button>}>
      <CopyLine text={state.address} strong />
    </Gate>
  );
}
