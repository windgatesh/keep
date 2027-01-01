# Personal server

You need Docker and a domain with HTTPS. Windgate refuses plain `http` addresses, except on `localhost`.

```sh
cp .env.personal.example .env
docker compose up -d --build
```

Write your address in `.env` first. The server listens on `127.0.0.1:8080`, so put your reverse proxy in front of it. With Caddy this is enough:

```
sync.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

## Accounts

```sh
docker compose exec sync /windgate-server user add ana
docker compose exec sync /windgate-server user list
docker compose exec sync /windgate-server user password ana
docker compose exec sync /windgate-server user remove ana
```

Changing a password signs out the devices of that account. Removing an account deletes its vault.

## Your own SSO

If you already run Keycloak, Authentik or something similar, [add it as a provider](providers.md). To use only that one, set `WINDGATE_ACCOUNTS=false`.

## In Windgate

Open **Settings › Profile**, write the address of your server and sign in. On the first device you choose the encryption key. On the others you enter the same one. Nobody can recover it, so keep it somewhere safe.
