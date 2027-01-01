"use client";

import { MemberGate } from "@/components/gate/MemberGate";
import { Sidebar } from "@/components/panel/Sidebar";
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

  if (state.me.role === "member") {
    return <MemberGate state={state} />;
  }

  return (
    <div className="min-h-dvh md:grid md:grid-cols-[248px_minmax(0,1fr)]">
      <Sidebar state={state} me={state.me} />
      <main className="min-w-0">{children}</main>
    </div>
  );
}
