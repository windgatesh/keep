"use client";

import { useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { getState } from "@/lib/session";
import type { ServerState } from "@/lib/types";

type Store = { state: ServerState | null; refresh: () => Promise<void> };

const ServerContext = createContext<Store>({ state: null, refresh: async () => {} });

export function ServerProvider({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<ServerState | null>(null);

  const refresh = useCallback(async () => {
    const { ok, data } = await getState();

    if (ok && data) {
      setState(data);
    }
  }, []);

  useEffect(() => {
    void Promise.resolve().then(refresh);
  }, [refresh]);

  const store = useMemo(() => ({ state, refresh }), [state, refresh]);

  return <ServerContext value={store}>{children}</ServerContext>;
}

export function useServer(): Store {
  return useContext(ServerContext);
}

export function useRedirect(target: string | null) {
  const router = useRouter();

  useEffect(() => {
    if (target) {
      router.replace(target);
    }
  }, [router, target]);
}

export function placeName(state: ServerState): string {
  return state.organization || new URL(state.address).host;
}
