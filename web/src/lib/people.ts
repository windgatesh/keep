import { api } from "@/lib/api";
import type { ActivityEvent, Person, Role } from "@/lib/types";

type Link = { link: string };

export function getPeople() {
  return api<{ people: Person[] }>("GET", "/people");
}

export function invite(name: string, email: string, role: Role) {
  return api<Link>("POST", "/invites", { name, email, role });
}

export function renewInvite(id: string) {
  return api<Link>("POST", `/invites/${id}/link`);
}

export function cancelInvite(id: string) {
  return api("DELETE", `/invites/${id}`);
}

export function changeRole(id: string, role: Role) {
  return api("PUT", `/people/${id}/role`, { role });
}

export function resetPassword(id: string) {
  return api<Link>("POST", `/people/${id}/reset`);
}

export function removePerson(id: string) {
  return api("DELETE", `/people/${id}`);
}

export function signOutDevice(id: string) {
  return api("DELETE", `/devices/${id}`);
}

export function getActivity() {
  return api<{ events: ActivityEvent[] }>("GET", "/events");
}
