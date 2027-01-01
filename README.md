# Windgate Server

The server that keeps [Windgate](https://github.com/windgatesh/windgate) in sync between devices. You host it. Hosts, passwords and private keys are encrypted on the device with a key that never reaches the server.

It has two modes:

| | `personal` | `business` |
| --- | --- | --- |
| For | You, your family, a homelab | A company and its employees |
| Sign in | Accounts of the server, your own SSO, or both | The SSO of the company, always |
| Accounts with a password | On | Off, unless you turn them on |
| Asks the SSO if the person is still active | Every 30 minutes | Every 5 minutes |
| A device stays signed in for | 90 days without use | 30 days without use |
| If the SSO can't confirm the person later | 30 days, then sign in again | 12 hours, then sign in again |

Windgate tells each person which one they are entering: **Company · Example** or **Personal · sync.example.com**. Without a server, Windgate can also sync through a Google account, which is always personal.

In both modes each person has their own vault. Shared vaults, permissions by group, key recovery and an audit log are not here yet.

- [Personal guide](docs/personal.md)
- [Business guide](docs/business.md)
- [Providers](docs/providers.md): Microsoft Entra ID, Google Workspace, Okta, Keycloak, Authentik and others

## Settings

| Variable | |
| --- | --- |
| `WINDGATE_MODE` | `personal` or `business`. Required, and Windgate shows it when people sign in. |
| `WINDGATE_ORGANIZATION` | Name of the company, shown in Windgate. Required in `business`. |
| `WINDGATE_URL` | Public address of the server. Required. |
| `WINDGATE_ACCOUNTS` | `true` or `false`, to change what the mode decides. |
| `WINDGATE_PROVIDERS` | Short names of your providers, such as `entra,google`. |
| `WINDGATE_PROVIDER_<NAME>_…` | `NAME`, `ISSUER`, `CLIENT_ID`, `CLIENT_SECRET` and `ALLOW` of each one. |
| `WINDGATE_LISTEN` | `:8080` by default. |
| `WINDGATE_DATA` | `/data` in the image. |
| `WINDGATE_TOKEN_LIFETIME` | `10m` by default. |

## Backups

Everything is in the `data` volume. Stop the container before you copy it, and keep the copy private: it holds the sessions of your people.
