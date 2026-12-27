# Install with Coolify

You need a Coolify server and a domain that points to it.

## 1. Add it

1. Choose **+ New → Public Repository**, with `https://github.com/OpenTodoApp/OpenTodoPeople` and the branch `main`.
2. Choose the build pack **Docker Compose**, and write `/coolify.yaml` as its location.

`SERVICE_URL_PEOPLE_8080` tells Coolify to send the domain to port 8080, and Coolify fills in `SERVICE_URL_PEOPLE` with that
domain.

## 2. Give it a domain

Under **Compose resources** open **People**, then **Manage Domains**. Replace the address Coolify made up with yours, such
as `https://people.example.com`. Does the old one end in `:8080`? Keep that at the end of yours: it is the port inside the
container. Save, and deploy.

In **Environment Variables**, `SERVICE_URL_PEOPLE` must now be the address people open, without a port. Keep one domain: the
app accepts changes only from that one.

## 3. Make your account

Open the **Logs** of the service and look for `code=`. Open the domain, enter the code, your name, email address and a
password. That is the server's one account: a server is for one person, and somebody else runs their own.

To choose the code yourself, set `OTPE_SETUP_CODE` (12 characters or more) in **Environment Variables**. To reach calendars
or an OpenTodo on your own network, set `OTPE_ALLOW_PRIVATE` to `true`.

## The public demo

The demo at `demo-people.open-todo.app` is the same resource with one more variable:

1. DNS: an `A` (or `CNAME`) record for `demo-people.open-todo.app` pointing at the Coolify server, as for `demo-family`.
2. In Coolify, add the resource as above, with the domain `https://demo-people.open-todo.app:8080`.
3. In **Environment Variables**, set `OTPE_DEMO` to `true`.
4. Turn on **Auto Deploy** so that every merge to `main` updates the demo.
5. Deploy. https://demo-people.open-todo.app offers **Try the demo**: each visitor gets a whole server of their
   own, with made-up people, deleted after a day and at each deploy. Signing in with a password and connecting anything are off.
   At most 40 visitors at once.

## The review server

`review-people.open-todo.app` is where the reviewers of an app store sign in, once People has a phone app. It is the resource
above with that domain and **without** `OTPE_DEMO`: an ordinary server with one account and made-up people. Make its account
right after the first deploy, with the code in the logs.

## Watch it

Set `OTPE_METRICS_TOKEN` in **Environment Variables** to let your Prometheus read `/metrics`, and point your uptime
monitor at `/readyz`. Everything else: [observability.md](observability.md).

## Back up

The server writes a backup of the database and its secrets to `/data/backups` once a day and keeps the newest 7
(`OTPE_BACKUPS` changes how many). Copy that folder off the server too, for example with Coolify's volume backups, which
should stop the container while they copy. Restoring and a drill: [backups.md](backups.md).

## If you forgot the password

The image has no shell, so Coolify's terminal cannot open the container. Open **Servers**, your server, **Terminal**
instead: find People's container with `docker ps`, then run `docker exec <container> /opentodopeople reset-password`. It
prints a new password and changes nothing else ([install.md](install.md#if-you-forgot-the-password)).

Without the terminal: in **Environment Variables**, set `OTPE_NEW_PASSWORD` to a password of 10 characters or more. Under
**Custom Start Command** write the line below, with your application's identifier (the last part of its address in Coolify)
in both places, and deploy. Then remove both, or every deploy sets that password again, and deploy once more.

```sh
docker compose -p <identifier> up -d && cd / && docker compose -p <identifier> exec -T people /opentodopeople reset-password
```

## If something is wrong

- **502, or No Available Server.** In **Manage Domains**, set the port to `8080` and deploy again.
- **`OTPE_PUBLIC_URL must start with https://`** in the logs: the domain is missing or has no `https://`. Correct it, then
  stop the service and deploy it.
