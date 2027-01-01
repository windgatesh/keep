import type { Permission } from "@/lib/permissions";

export type Mode = "" | "personal" | "business";

export type Me = { id: string; name: string; email: string; admin: boolean; permissions: Permission[] };
export type ProviderChoice = { id: string; name: string };

export type ServerState = {
  setup: boolean;
  managed: boolean;
  mode: Mode;
  organization: string;
  address: string;
  accounts: boolean;
  twoStep: boolean;
  providers: ProviderChoice[];
  version: string;
  logo: string;
  me: Me | null;
};

export type Step = { ticket: string; picture?: string; secret?: string };
export type Device = { id: string; name: string; system: string; version: string; seen: number };

export type Person = {
  id: string;
  name: string;
  email: string;
  admin: boolean;
  permissions: Permission[];
  provider: string;
  managed: boolean;
  invited: boolean;
  expires: number;
  devices: Device[];
};

export type Access = "use" | "edit";
export type TeamPerson = { id: string; access: Access; waiting: boolean };
export type Team = { id: string; name: string; provider: string; group: string; servers: number; keys: number; people: TeamPerson[] };

export type ActivityEvent = { id: number; at: number; actor: string; action: string; subject: string };
export type ProviderInput = { name: string; issuer: string; clientId: string; secret: string; allow: string[] };
