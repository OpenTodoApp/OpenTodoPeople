# Install OpenTodo People

People is one program with its database inside. Pick the row that is yours.

| You have | Use |
| --- | --- |
| A computer or server with Docker | [Docker](#docker), [Podman](#podman), [Portainer](#portainer) |
| A home server | [Umbrel](#umbrel), [CasaOS](#casaos), [Unraid](#unraid), [TrueNAS](#truenas), [Synology](#synology), [Runtipi](#runtipi), [Cosmos](#cosmos), [Home Assistant](#home-assistant) |
| A server panel | [Coolify](#coolify), [Dokploy](#dokploy), [CapRover](#caprover), [Easypanel](#easypanel) |
| No server | A cloud account: [Render](#render), [Railway](#railway), [Fly.io](#flyio) |
| A Kubernetes cluster | [Kubernetes](#kubernetes) |
| No Docker | [Linux packages](#linux-packages), [Homebrew](#homebrew), [Uberspace](#uberspace), [Windows](#windows), [the program alone](#the-program-alone) |

An app marked *not in the store yet* installs from the file named beside it.

## The first visit

People asks for a **setup code**, then you make your account. A server is for one person.

- If you chose the code (`OTPE_SETUP_CODE`, 12 characters or more) or your platform made one, use that.
- Otherwise it is in the log, after `code=`, and changes at every start until the account exists.

Two settings matter to most people; [the others](../README.md#run-it) can wait.

- `OTPE_PUBLIC_URL`: the https address people open, such as `https://people.example.com`. Leave it empty at home. Set it on
  a server the internet reaches: changes from any other address are then refused.
- `OTPE_ALLOW_PRIVATE`: `true` lets People reach calendars, address books, webhooks and an OpenTodo on your own network.

Everything People knows is in `/data`, with [a backup a day](backups.md) in `/data/backups`. Copy that folder somewhere
else too.

**Https.** Put a reverse proxy with a certificate in front (Caddy, Traefik, Nginx Proxy Manager) and set
`OTPE_PUBLIC_URL`. It must pass the `Host` header. Installing People as an app on a phone, its
notifications, opening without a connection and the phone's contacts need https. The proxy must also let `PROPFIND` and `REPORT`
through, for the contacts.

### Sign in with your own provider

People can sign you in with Authentik, Keycloak, Authelia, Zitadel, Pocket ID or any other OpenID Connect provider, with its
second factor and passkeys.

1. At the provider, make a client (authorization code, PKCE S256) with this redirect URI:
   `https://people.example.com/api/v1/oidc/callback`, with your own address.
2. Give People these variables and start it again:
   - `OTPE_PUBLIC_URL`: People's address, as in the redirect URI.
   - `OTPE_OIDC_ISSUER`: the provider's https address, such as `https://auth.example.com/application/o/people/` (Authentik) or
     `https://sso.example.com/realms/home` (Keycloak).
   - `OTPE_OIDC_CLIENT_ID` and `OTPE_OIDC_CLIENT_SECRET`. A public client has no secret.
   - `OTPE_OIDC_DISPLAY_NAME`: what the button calls it.
3. In People, open **Settings › Account** and press **Connect**. Only the identity you connect there can come in, whoever else
   the provider knows.

To refuse the password from then on, set `OTPE_OIDC_SSO_ONLY=true`. It counts only while your identity is connected, so you can
set it from the start. The `otpe` command, agents and the phone's contacts go on with their own tokens and passwords.

**The provider is gone, or no longer knows you?** Set `OTPE_OIDC_SSO_ONLY=false` and start People again, or run
[`reset-password`](#if-you-forgot-the-password): it disconnects the provider and gives you a new password.

People follows no redirect of the provider's. If the provider's certificate is from an
authority of your own, name its file in `SSL_CERT_FILE`, together with the public ones. When something fails, the sign-in page
says so and the log says why, on the line `signing in with the provider`.

## Docker

```sh
docker run -d --name people --restart unless-stopped -p 8082:8080 -v people:/data ghcr.io/opentodoapp/opentodopeople
docker logs people 2>&1 | grep code=
```

Open `http://<the computer's address>:8082`. With Docker Compose, take [`compose.yaml`](../compose.yaml) and run
`docker compose up -d`; to update, `docker compose pull && docker compose up -d`.

The image runs as user 65532 and has no shell. If you mount a folder instead of a volume, give it to that user:
`chown 65532:65532 <folder>`.

## Podman

Podman 4.6 or later runs it as a systemd service of your user:

```sh
mkdir -p ~/.config/containers/systemd && cd ~/.config/containers/systemd
base=https://raw.githubusercontent.com/OpenTodoApp/OpenTodoPeople/main/deploy/podman
curl -fO $base/opentodo-people.container -fO $base/opentodo-people.volume
systemctl --user daemon-reload && systemctl --user start opentodo-people
loginctl enable-linger
podman logs opentodo-people 2>&1 | grep code=
```

Open port 8082. `podman auto-update` installs new versions.

## Portainer

**Settings → App Templates**, set the URL to
`https://raw.githubusercontent.com/OpenTodoApp/OpenTodoPeople/main/deploy/portainer/templates.json`, then **App
Templates → OpenTodo People**. Write a setup code, deploy, open port 8082. To update: **Recreate** with **Re-pull image**.

## Umbrel

*Not in the store yet*, and umbrelOS installs only from stores: the package is ready in
[`deploy/umbrel`](../deploy/umbrel). Once listed, the setup code is the password Umbrel shows for the app.

## CasaOS

*Not in the store yet.* **App Store → Custom Install → Import**, and paste
[`docker-compose.yml`](../deploy/casaos/docker-compose.yml). Write a code of your own in `OTPE_SETUP_CODE`, install, and
open port 8419. The same on ZimaOS.

## Unraid

In Unraid's terminal:

```sh
wget -O /boot/config/plugins/dockerMan/templates-user/my-OpenTodo-People.xml \
  https://raw.githubusercontent.com/OpenTodoApp/OpenTodoPeople/main/deploy/unraid/opentodo-people.xml
mkdir -p /mnt/user/appdata/opentodo-people && chown 65532:65532 /mnt/user/appdata/opentodo-people
```

Then **Docker → Add Container**, choose **OpenTodo-People** under *User templates*, write a setup code and **Apply**. Leave
**Use Tailscale** off: it needs a shell the image does not have.

## TrueNAS

1. Make a dataset, such as `tank/apps/opentodo-people`, owned by `apps` (568).
2. **Apps → Discover Apps → ⋮ → Install via YAML**, name it `opentodo-people` and paste
   [`compose.yaml`](../deploy/truenas/compose.yaml) with the path of your dataset and a setup code.
3. Open port 30537. To update, change the version in the YAML.

## Synology

On DSM 7.2 or later, make the folders `docker/opentodo-people/data` in File Station. In **Container Manager → Project →
Create**, choose `/docker/opentodo-people` and paste [`compose.yaml`](../deploy/synology/compose.yaml), with a setup code and
the `uid:gid` of the account that owns the folder in `user`. Open port 8082. To update: **Stop**, then **Build**.

## Runtipi

In **Settings → App Stores → Add App Store**, add OpenTodo's own store,
`https://github.com/OpenTodoApp/opentodo-runtipi`, then install **OpenTodo People** from it. It asks you to choose the
setup code.

## Cosmos

*Not in the market yet.* **ServApps → Import Compose File** with
[`cosmos-compose.json`](../deploy/cosmos/cosmos-compose.json). Cosmos makes the setup code, shows it at the end, and
keeps People up to date.

## Home Assistant

On Home Assistant OS and Supervised, add OpenTodo's own add-on repository,
`https://github.com/OpenTodoApp/opentodo-homeassistant-addons`, in the add-on store (**⋮ → Repositories**), then install
**OpenTodo People** from it. Write a setup code in **Configuration**, start it, open port 8082.

## Coolify

**+ New → Docker Compose Empty**, paste [`opentodo-people.yaml`](../deploy/coolify/opentodo-people.yaml), set the domain,
deploy. The setup code is `SERVICE_PASSWORD_SETUP` in **Environment Variables**. **Deploy** updates it. To build from the
repository instead: [coolify.md](coolify.md).

## Dokploy

*Not in the catalogue yet.* Make a **Compose** service, paste
[`docker-compose.yml`](../deploy/dokploy/opentodo-people/docker-compose.yml), set `OTPE_SETUP_CODE` under **Environment**, add
a domain on port 8080, deploy. Once it has https, set `OTPE_PUBLIC_URL` too.

## CapRover

**Apps → One-Click Apps → TEMPLATE**, paste [`opentodo-people.yml`](../deploy/caprover/opentodo-people.yml). The last screen
shows the setup code and how to turn on https.

## Easypanel

*Not in the templates yet.* Add an **App** with the image `ghcr.io/opentodoapp/opentodopeople:latest`, a volume on `/data`,
a domain on port 8080, and `OTPE_SETUP_CODE` and `OTPE_PUBLIC_URL=https://$(PRIMARY_DOMAIN)` in **Environment**.

## Render

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/OpenTodoApp/OpenTodoPeople&path=deploy/render/render.yaml)

It needs a paid instance, because the free ones cannot keep data. The setup code is `OTPE_SETUP_CODE` under
**Environment**. To update: **Manual Deploy → Deploy latest reference**.

## Railway

**New Project → Docker Image** → `ghcr.io/opentodoapp/opentodopeople:latest`. Attach a volume on `/data`, generate a domain on
port 8080, and set the variables in [`template.json`](../deploy/railway/template.json), with a setup code of your own.

## Fly.io

```sh
curl -fO https://raw.githubusercontent.com/OpenTodoApp/OpenTodoPeople/main/deploy/fly/fly.toml
fly launch --copy-config --no-deploy --name <app> --region <region>
fly secrets set OTPE_SETUP_CODE=<12 characters or more>
```

Set `OTPE_PUBLIC_URL` in `fly.toml` to `https://<app>.fly.dev`, then `fly deploy`; the same command updates it. Never run
two machines: the database has one writer.

## Kubernetes

```sh
helm install opentodo-people oci://ghcr.io/opentodoapp/charts/opentodo-people --namespace opentodo-people --create-namespace
```

It prints how to read the setup code and open the app. [`values.yaml`](../deploy/helm/opentodo-people/values.yaml) has the
Ingress, the Gateway API route, the volume and the variables. `helm upgrade` updates it; `helm uninstall` leaves the data.
From a clone: `helm install opentodo-people deploy/helm/opentodo-people`.

## Linux packages

For Debian, Ubuntu, Fedora and their relatives with systemd 247 or later. Take the `.deb` or `.rpm` of your processor
from the [latest release](https://github.com/OpenTodoApp/OpenTodoPeople/releases/latest):

```sh
sudo apt install ./opentodopeople_*_amd64.deb   # or: sudo dnf install ./opentodopeople_*_amd64.rpm
sudo systemctl enable --now opentodopeople
sudo journalctl -u opentodopeople | grep code=
```

Open port 8080. Settings are in `/etc/opentodopeople.env` (then `sudo systemctl restart opentodopeople`), data in
`/var/lib/opentodopeople`. The service has a user of its own and can write nowhere else. `otpe`, the command line, comes with
it. Installing a newer package updates and restarts it; removing it leaves the data.

To restore a backup, with the service's own user:

```sh
sudo systemctl stop opentodopeople
sudo systemd-run --pipe --wait -p DynamicUser=yes -p User=opentodopeople -p StateDirectory=opentodopeople \
  -E OTPE_DATA_DIR=/var/lib/opentodopeople /usr/bin/opentodopeople restore /var/lib/opentodopeople/backups/<archive>
sudo systemctl start opentodopeople
```

## Homebrew

On macOS and Linux:

```sh
brew install opentodoapp/tap/opentodo-people
brew services start opentodo-people
grep code= "$(brew --prefix)/var/log/opentodo-people.log"
```

Open `http://localhost:8082`. It answers only on this computer, and `otpe` comes with it.

## Uberspace

On an Uberspace 8, over SSH:

```sh
mkdir -p ~/people/data && cd ~/people
curl -fL -o opentodopeople https://github.com/OpenTodoApp/OpenTodoPeople/releases/latest/download/opentodopeople-linux-amd64
chmod +x opentodopeople
uberspace service add people "$HOME/people/opentodopeople" --workdir "$HOME/people" \
  --env OTPE_DATA_DIR="$HOME/people/data" --env OTPE_ADDR=:8082 --env OTPE_PUBLIC_URL="https://$USER.uber.space"
uberspace web backend add / port 8082 --force
journalctl --user -u people | grep code=
```

`--force` replaces what your address serves now; for a domain of your own, see
[Uberspace's manual](https://u8manual.uberspace.de/web_backends/) and set `OTPE_PUBLIC_URL` to it. To update, stop it
(`systemctl --user stop people`), run the `curl` and `chmod` lines again, and start it.

## Windows

With [Scoop](https://scoop.sh):

```powershell
scoop bucket add opentodo https://github.com/OpenTodoApp/scoop-bucket
scoop install opentodo-people
opentodopeople
```

Open `http://localhost:8080`; the code is in the window. People runs while that window is open.

## The program alone

Each [release](https://github.com/OpenTodoApp/OpenTodoPeople/releases/latest) has it for Linux, macOS, Windows and FreeBSD,
with nothing else to install:

```sh
chmod +x opentodopeople-linux-amd64
OTPE_DATA_DIR=./data ./opentodopeople-linux-amd64
```

To keep it running on a Linux with systemd, copy the program to `/usr/bin/opentodopeople` and
[`opentodopeople.service`](../deploy/systemd/opentodopeople.service) to `/etc/systemd/system/`. Check a download with
`sha256sum -c SHA256SUMS --ignore-missing`.

## If you forgot the password

Run `reset-password` on the server, while People runs. It prints a new password, signs every device out and disconnects your
provider, if you sign in with one; your people, settings, tokens and app passwords stay.

```sh
docker exec <container> /opentodopeople reset-password
```

Sign in with it, then choose your own under **Settings**. If your platform hides passwords in what a command prints, put one
of 10 characters or more in the variable `OTPE_NEW_PASSWORD` first: the command sets that and does not print it. The variable
does nothing by itself; remove it afterwards. From the binary: `OTPE_DATA_DIR=/path/to/data opentodopeople
reset-password`. From a Linux package:

```sh
sudo systemd-run --pipe --wait -p DynamicUser=yes -p User=opentodopeople -p StateDirectory=opentodopeople \
  -E OTPE_DATA_DIR=/var/lib/opentodopeople /usr/bin/opentodopeople reset-password
```

## If something is wrong

- **`wrong_address`**: `OTPE_PUBLIC_URL` names another address than the one you opened, or a proxy does not pass `Host`.
- **`permission denied`** in the log: the data folder belongs to somebody else. Give it to the user People runs as (65532
  in the image).
- **You cannot stay signed in**: `OTPE_PUBLIC_URL` says https and you open People over http.
