export type Role = "owner" | "admin" | "member";
export type Mode = "" | "personal" | "business";

export type Me = { id: string; name: string; email: string; role: Role };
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
  me: Me | null;
};

export type Step = { ticket: string; picture?: string; secret?: string };
export type Device = { id: string; name: string; system: string; version: string; seen: number };

export type Person = {
  id: string;
  name: string;
  email: string;
  role: Role;
  provider: string;
  managed: boolean;
  invited: boolean;
  expires: number;
  devices: Device[];
};

export type ActivityEvent = { id: number; at: number; actor: string; action: string; subject: string };
export type ProviderInput = { name: string; issuer: string; clientId: string; secret: string; allow: string[] };
