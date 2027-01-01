import { api } from "@/lib/api";
import type { Permission } from "@/lib/permissions";
import type { ActivityEvent, Person } from "@/lib/types";

type Link = { link: string };

export function getPeople() {
  return api<{ people: Person[] }>("GET", "/people");
}

export function invite(name: string, email: string) {
  return api<Link>("POST", "/invites", { name, email });
}

export function renewInvite(id: string) {
  return api<Link>("POST", `/invites/${id}/link`);
}

export function cancelInvite(id: string) {
  return api("DELETE", `/invites/${id}`);
}

export function changePermissions(id: string, permissions: Permission[]) {
  return api("PUT", `/people/${id}/permissions`, { permissions });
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

export function lastSeen(person: Person): number {
  return Math.max(0, ...person.devices.map((device) => device.seen));
}

const recentFor = 24 * 3600;

export function isRecent(seen: number): boolean {
  return Date.now() / 1000 - seen < recentFor;
}
