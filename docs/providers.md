# Providers

Any provider with OpenID Connect works. SAML and LDAP work through one that speaks both, such as Keycloak or Authentik.

Your provider only talks to this server, never to the devices, so every one is set up the same way:

- Type of application: **web**, with the authorization code flow
- Redirect address: `https://sync.example.com/oauth/callback`
- ID tokens signed with RS256 or ES256

Then fill in the rest in the setup page or in **Sign-in**. You can connect several.

If you keep the settings in `.env`, give it a short name and write it there:

```sh
WINDGATE_PROVIDERS=okta,google
WINDGATE_PROVIDER_OKTA_NAME=Okta
WINDGATE_PROVIDER_OKTA_ISSUER=https://company.okta.com
WINDGATE_PROVIDER_OKTA_CLIENT_ID=…
WINDGATE_PROVIDER_OKTA_CLIENT_SECRET=…
```

The issuer has to match what the provider announces, down to the last slash. The log of the server says at start whether each provider is ready.

`ALLOW` limits who enters, with domains or whole addresses: `example.com,ana@gmail.com`. It only trusts addresses the provider marks as verified.

## Groups for teams

A team can follow a group of your SSO. The server reads the `groups` claim at every sign-in and renewal, so the provider has to send it:

- **Keycloak**: add a **Group Membership** mapper called `groups` to the client
- **Okta**: add a `groups` claim to the ID token of the app
- **Authentik**: it sends them in the `profile` scope
- **Entra ID**: **Token configuration › Add groups claim**. It sends the ID of each group and not its name, so write the ID in the team
- **Google**: it doesn't send groups. Pick the people by hand

## Microsoft Entra ID

1. **App registrations › New registration**, for accounts in this organization only. Platform **Web**, with the redirect address.
2. **Certificates & secrets › New client secret**. Write down when it expires: sync stops that day until you change it.
3. To choose who can use it, open the app in **Enterprise applications**, set **Assignment required** and add people or groups.

Issuer: `https://login.microsoftonline.com/<tenant id>/v2.0`. The `common` address doesn't work. Entra doesn't mark addresses as verified, so limit people with assignments and not with `ALLOW`.

## Google Workspace

1. In Google Cloud, set up the consent screen as **Internal**.
2. **Credentials › Create OAuth client**, type **Web application**, with the redirect address.

Issuer: `https://accounts.google.com`. `ALLOW` is required, or anyone with a Google account could enter. Use the domain of your company, or your own address on a personal server.

## Okta

1. **Create App Integration**, OIDC, **Web Application**.
2. Turn on the **Refresh Token** grant and add the redirect address.
3. Assign people or groups.

Issuer: `https://<company>.okta.com`.

## Keycloak

1. **Clients › Create client**, OpenID Connect, with **Client authentication** on and only **Standard flow**.
2. Add the redirect address. The secret is in **Credentials**.

Issuer: `https://<host>/realms/<realm>`. People need the `offline_access` role, which Keycloak gives by default.

## Authentik

1. Create an application with an **OAuth2/OpenID Provider**, type **Confidential**, and choose a signing key.
2. Add the redirect address and the `offline_access` scope.

Issuer: `https://<host>/application/o/<application>/`, with the last slash.

## Status

| Provider | Tested with a real sign-in |
| --- | --- |
| Keycloak | Yes |
| Entra ID, Google, Okta, Authentik | Not yet |
