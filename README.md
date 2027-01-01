# Windgate Server

The server that keeps [Windgate](https://github.com/windgatesh/windgate) in sync between devices. You host it. Hosts, passwords and private keys are encrypted on the device with a key that never reaches the server.

## Start

You need Docker and a domain with HTTPS. Write your address in `.env` and start it:

```sh
cp .env.example .env
docker compose up -d --build
docker compose logs sync
```

Put your reverse proxy in front of `127.0.0.1:8080`, open your address in a browser and enter the code from the log. The setup page asks who the server is for and how people sign in, and makes you the admin.

| | Personal | Company |
| --- | --- | --- |
| For | You, your family, a homelab | A company and its employees |
| Sign in | Accounts of the server, an SSO, or both | Accounts of the server, an SSO, or both |
| Two-step verification | Off, you can turn it on | On, you can turn it off |
| Activity | No | Yes, for 90 days |
| Asks the SSO if the person is still active | Every 30 minutes | Every 5 minutes |
| A device stays signed in for | 90 days without use | 30 days without use |
| If the SSO can't confirm the person later | 30 days, then sign in again | 12 hours, then sign in again |

Windgate tells each person which one they are entering: **Company · Example** or **Personal · sync.example.com**.

## Panel

The same address is the panel, for the admins and the people they choose:

- **Overview**: devices, people, sign-ins, and how many syncs there were each hour. The server only counts them: it doesn't know whose they were or what changed
- **People**: invite with a link that works once, see devices, sign them out, reset passwords, remove people
- **Teams**: who gets which servers, picked by hand or from a group of your SSO. Only in company mode
- **Sign-in**: two-step verification and your SSO
- **Activity**: who signed in and who changed what
- **Settings**: name, logo and address

An admin can give each person permission to manage people, manage teams, manage sign-in or see the activity. Only the terminal makes admins:

```sh
docker compose exec sync /windgate-server admin add <email>
docker compose exec sync /windgate-server admin remove <email>
```

An SSO brings its own second step, so two-step verification is for the accounts of the server.

Each person has their own vault, and each team shares another one. The server only stores both sealed. Key recovery is not here yet.

- [Personal guide](docs/personal.md)
- [Business guide](docs/business.md)
- [Providers](docs/providers.md): Microsoft Entra ID, Google Workspace, Okta, Keycloak, Authentik and others

## Settings

Only the address is required. Set `WINDGATE_MODE` to keep the rest in the file too: the panel then shows it without changing it, and the setup page only creates the admin. `.env.managed.example` is a start.

| Variable | |
| --- | --- |
| `WINDGATE_MODE` | `personal` or `business`. Without it, the setup page decides. |
| `WINDGATE_ORGANIZATION` | Name of the company, shown in Windgate. Required in `business`. |
| `WINDGATE_URL` | Public address of the server. Required. |
| `WINDGATE_ACCOUNTS` | `true` or `false`. In `business` they are off when there is a provider. |
| `WINDGATE_PROVIDERS` | Short names of your providers, such as `entra,google`. |
| `WINDGATE_PROVIDER_<NAME>_…` | `NAME`, `ISSUER`, `CLIENT_ID`, `CLIENT_SECRET` and `ALLOW` of each one. |
| `WINDGATE_LISTEN` | `:8080` by default. |
| `WINDGATE_DATA` | `/data` in the image. |
| `WINDGATE_TOKEN_LIFETIME` | `10m` by default. |

## Backups

Everything is in the `data` volume. Stop the container before you copy it, and keep the copy private: it holds the sessions of your people.
