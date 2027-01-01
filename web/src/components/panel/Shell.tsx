"use client";

import { MemberGate } from "@/components/gate/MemberGate";
import { Header } from "@/components/panel/Header";
import { useRedirect, useServer } from "@/lib/server-state";
import type { ServerState } from "@/lib/types";

function gateFor(state: ServerState | null): string | null {
  if (state?.setup) {
    return "/setup";
  }

  if (state && !state.me) {
    return "/login";
  }

  return null;
}

export function Shell({ children }: { children: React.ReactNode }) {
  const { state } = useServer();

  useRedirect(gateFor(state));

  if (!state?.me || state.setup) {
    return null;
  }

  if (!state.me.admin && state.me.permissions.length === 0) {
    return <MemberGate state={state} />;
  }

  return (
    <div className="min-h-dvh bg-well">
      <Header state={state} me={state.me} />
      <main>{children}</main>
    </div>
  );
}
