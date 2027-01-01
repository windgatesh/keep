import { api } from "@/lib/api";
import type { Access, Team } from "@/lib/types";

export function getTeams() {
  return api<{ teams: Team[] }>("GET", "/teams");
}

export function createTeam(name: string, provider: string, group: string) {
  return api<{ id: string }>("POST", "/teams", { name, provider, group });
}

export function deleteTeam(id: string) {
  return api("DELETE", `/teams/${id}`);
}

export function setTeamPerson(team: string, person: string, access: Access) {
  return api("PUT", `/teams/${team}/people/${person}`, { access });
}

export function removeTeamPerson(team: string, person: string) {
  return api("DELETE", `/teams/${team}/people/${person}`);
}
