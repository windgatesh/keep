# Company server

```sh
cp .env.example .env
docker compose up -d --build
docker compose logs sync
```

Write your address in `.env` first, and put the server behind your HTTPS proxy. Then open the address in a browser, enter the code from the log and choose **Company**.

People can sign in in two ways, and both work at the same time.

## Accounts on the server

No other service is needed. In **People**, invite someone and send them the link yourself: the server doesn't send emails. The link works once, for 3 days. They choose a password and protect the account with an authenticator app.

If someone loses their phone or password, use **Reset password**. It gives you a new link, and their devices sign out when they use it.

## The SSO of the company

Register Windgate in your provider, decide there who can use it, and connect it in the setup page or in **Sign-in**. [Providers](providers.md) has the steps for each one. The first person who signs in during the setup is the admin.

## Teams

A team shares servers and SSH keys. Create it in **Teams** and add people by hand, or connect it to a group of your SSO. With a group, people join and leave when the SSO says so.

- **Use**: connect to the servers of the team
- **Edit**: also add, change and remove them. Give it to at least one person, because the servers are added from the Windgate app and not from the panel

The servers of a team are sealed with a key that only its people have. When someone joins, the app of a teammate hands them the key the next time it syncs, so they may wait a moment.

- When someone leaves, their apps remove the servers of the team on the next sync, and the app of someone with **Edit** changes the key. Change the passwords and SSH keys they used: a person can copy what they could open
- The server decides who is in each team. Whoever controls the server could add themselves and wait for a key, so protect it and its admins
- If everybody in a team loses their key, its servers can't be recovered

## When someone leaves

Remove them in **People**, or from the terminal:

```sh
docker compose exec sync /windgate-server user remove <email>
docker compose exec sync /windgate-server member list
docker compose exec sync /windgate-server member remove <id>
```

Their devices sign out and their vault is deleted from the server. Accounts of the server are `user`, people of the SSO are `member`.

If they enter with the SSO, disabling them there is enough to stop the sync within about 15 minutes, as long as the provider ends their sessions.

What their devices already downloaded stays there. Change the passwords and remove the SSH keys they had access to.

## Encryption keys

Each person chooses their own encryption key and the company can't recover it. If someone forgets it, their data is only on the devices that already have it.

## If you lose the admin

```sh
docker compose exec sync /windgate-server admin add <email>
```

With a lost authenticator app, set a new password with `user password <email>` and turn off the second step with `user code <email>`.
