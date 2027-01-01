"use client";

import { useState } from "react";
import { Avatar } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Fold } from "@/components/ui/Fold";
import { SureButton } from "@/components/ui/SureButton";
import { SystemIcon } from "@/components/ui/SystemIcon";
import { formatAgo } from "@/i18n/format";
import { t } from "@/i18n/t";
import { cancelInvite, changeRole, removePerson, renewInvite, resetPassword, signOutDevice } from "@/lib/people";
import { toast } from "@/lib/toast";
import type { Device, Person } from "@/lib/types";

const shownIcons = 4;

type PersonRowProps = { person: Person; owner: boolean; open: boolean; onToggle: () => void; onChanged: () => Promise<void> };

function subtitle(person: Person): string {
  if (!person.invited) {
    return person.email;
  }

  return t(person.expires * 1000 < Date.now() ? "people.expired" : "people.waiting");
}

export function PersonRow({ person, owner, open, onToggle, onChanged }: PersonRowProps) {
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);
  const admin = person.role === "admin";

  async function createLink() {
    setBusy(true);
    const { status, data } = await (person.invited ? renewInvite(person.id) : resetPassword(person.id));
    setBusy(false);

    if (status === 201 && data) {
      setLink(data.link);
      await onChanged();
    }
  }

  async function switchRole() {
    setBusy(true);
    const { status } = await changeRole(person.id, admin ? "member" : "admin");
    setBusy(false);

    if (status === 204) {
      toast(t(admin ? "people.isMember" : "people.isAdmin", { name: person.name }));
      await onChanged();
    }
  }

  async function remove() {
    const { status } = await (person.invited ? cancelInvite(person.id) : removePerson(person.id));

    if (status === 204) {
      toast(t("people.removed", { name: person.name }));
      await onChanged();
    }
  }

  async function signOutOne(device: Device) {
    const { status } = await signOutDevice(device.id);

    if (status === 204) {
      toast(t("people.signedOut", { name: device.name || t("people.device") }));
      await onChanged();
    }
  }

  return (
    <div className="border-b border-line">
      <button type="button" aria-expanded={open} onClick={onToggle} className="flex min-h-[76px] w-full items-center gap-3 py-3 text-left -outline-offset-2 md:gap-4">
        <Avatar name={person.name} />
        <span className="min-w-0 flex-1">
          <b className="block truncate text-base font-semibold">{person.name}</b>
          <small className="block truncate text-sm text-soft">{subtitle(person)}</small>
        </span>
        <span className="flex items-center gap-3">
          {person.devices.slice(0, shownIcons).map((device) => (
            <SystemIcon key={device.id} system={device.system} />
          ))}
        </span>
      </button>
      <Fold open={open}>
        {person.devices.map((device) => (
          <div key={device.id} className="flex min-h-[34px] items-center gap-3.5">
            <SystemIcon system={device.system} />
            <span className="min-w-0 truncate">{device.name || t("people.device")}</span>
            <small className="ml-auto flex-none text-sm text-soft">{formatAgo(device.seen)}</small>
            {(person.managed || owner) && (
              <button type="button" onClick={() => signOutOne(device)} className="flex-none text-sm text-soft transition-colors duration-150 hover:text-red">
                {t("common.signOut")}
              </button>
            )}
          </div>
        ))}
        <p className="text-sm text-soft">{t("people.with", { role: t(`role.${person.role}`), way: person.provider || t("common.email").toLowerCase() })}</p>
        {person.managed && (
          <div className="mt-1.5 flex flex-wrap gap-2">
            {person.provider === "" && (
              <Button small disabled={busy} onClick={createLink}>
                {t(person.invited ? "people.newLink" : "people.reset")}
              </Button>
            )}
            {owner && !person.invited && (
              <Button small disabled={busy} onClick={switchRole}>
                {t(admin ? "people.makeMember" : "people.makeAdmin")}
              </Button>
            )}
            <SureButton label={t(person.invited ? "people.cancelInvite" : "people.remove")} question={t(person.invited ? "common.sure" : "people.removeSure")} onConfirm={remove} />
          </div>
        )}
        {link && (
          <>
            <p className="text-sm text-soft">{t(person.invited ? "people.send" : "people.sendReset", { name: person.name })}</p>
            <CopyLine text={link} strong />
          </>
        )}
      </Fold>
    </div>
  );
}
