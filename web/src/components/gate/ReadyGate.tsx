"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { t } from "@/i18n/t";
import { useRedirect, useServer } from "@/lib/server-state";
import { dropDraft } from "@/lib/setup-draft";

export function ReadyGate() {
  const { state } = useServer();
  const router = useRouter();

  useRedirect(state && !state.me ? "/" : null);
  useEffect(dropDraft, []);

  if (!state?.me) {
    return null;
  }

  return (
    <Gate
      title={t("setup.ready.title")}
      text={t("setup.ready.text")}
      onSubmit={() => router.replace("/")}
      footer={
        <Button type="submit" tone="strong" size="large" className="flex-1">
          {t("setup.ready.open")}
        </Button>
      }
    >
      <CopyLine text={state.address} />
    </Gate>
  );
}
