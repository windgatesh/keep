import type { Me, Person } from "@/lib/types";

export const permissions = ["people", "teams", "sign-in", "activity"] as const;

export type Permission = (typeof permissions)[number];

const safeEmail = /^[\w.+-]+@[\w.-]+$/;

export function may(who: Pick<Me, "admin" | "permissions">, permission: Permission): boolean {
  return who.admin || who.permissions.includes(permission);
}

export function adminCommand(person: Person): string {
  const name = safeEmail.test(person.email) ? person.email : person.id;

  return `docker compose exec sync /windgate-server admin ${person.admin ? "remove" : "add"} ${name}`;
}
