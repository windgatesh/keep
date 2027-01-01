# Business server

People sign in with the SSO of the company. The server won't start in this mode without one.

1. Register Windgate in your provider. [Providers](providers.md) has the steps for each one.
2. Decide there who can use it, by assigning people or groups to the application.
3. Fill in `.env` and start the server behind your HTTPS proxy:

```sh
cp .env.business.example .env
docker compose up -d --build
```

4. Give your people the address of the server. In Windgate they open **Settings › Profile**, write it and sign in.

## When someone leaves

Disable them in your provider. Their devices stop syncing within about 15 minutes, as long as the provider ends their sessions.

```sh
docker compose exec sync /windgate-sync member list
docker compose exec sync /windgate-sync member remove <id>
```

`member remove` signs out all their devices and deletes their vault from the server.

What their devices already downloaded stays there. Change the passwords and remove the SSH keys they had access to.

## Encryption keys

Each person chooses their own encryption key and the company can't recover it. If someone forgets it, their data is only on the devices that already have it.

## Accounts with a password

They are off. `WINDGATE_SYNC_ACCOUNTS=true` turns them on next to the SSO, for example for an external contractor.
