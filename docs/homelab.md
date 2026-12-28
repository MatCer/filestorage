# Running this fork at home

This is [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser) with four additions:

- **A public port that serves only shares.** Point a Cloudflare tunnel at it; the app itself stays on your VPN.
- **Shared with you.** Shares addressed to a user show up in their sidebar.
- **Spreadsheets.** xlsx, xls, ods, xlsm and xlsb open in the browser, without a document server. docx, pdf, images, video and text already did.
- **A Nextcloud-like look**: coloured top bar, New button next to the path, plain list rows with checkboxes and quick actions.

Everything else, including quotas, WebDAV and access rules, is documented at [filebrowserquantum.com](https://filebrowserquantum.com).

## Install

1. Mount the NAS on the machine that runs Docker and create `users/` and `shared/` in it, writable by `PUID`.
   In an unprivileged Proxmox LXC, mount it on the Proxmox host and pass it in with `mpX:`.
   Docker can also mount NFS or SMB itself, see the end of [compose.yaml](../deploy/compose.yaml).
2. Copy [deploy/](../deploy) into a Dockge stack, rename `.env.example` to `.env` and fill it in.
   Create `data/` next to it, owned by `PUID`.
3. Start it and sign in as `admin`.

| Port in the container | Who may reach it | What it serves |
|---|---|---|
| 80 | reverse proxy, VPN, LAN | the whole app |
| 8081 | Cloudflare tunnel | `/public/share/…` and what those pages need |

## authentik

Create an **OAuth2/OpenID provider** and an application with the slug `files`:

- Client type: confidential
- Redirect URI (strict): `https://files.example.com/api/auth/oidc/callback`
- Signing key: any certificate, for example the self-signed one
- Scopes: `openid`, `email`, `profile`

Put the client ID and secret into `.env`. Users are created at first login with their own folder.
Members of the authentik group `files-admins` become administrators. An administrator sees the folders of all
users under *My files*, so for daily use a normal account is more pleasant.
An existing password account is not taken over by an SSO login with the same name.
If authentik is down, shares, WebDAV and the local `admin` keep working.

## Moving from Nextcloud

`import-nextcloud` from [deploy/](../deploy) creates the users and copies their files. Run it on the Docker host that
runs both Nextcloud and this app:

```bash
./import-nextcloud                          # shows the plan, changes nothing
./import-nextcloud --go --as admin=martin   # imports, "admin" becomes "martin"
```

- Names must match the user names in authentik, because imported accounts sign in through SSO. Rename with `--as`.
- Quotas and modification times come along. Passwords, trash, old versions, shares, group folders, calendars and
  contacts do not.
- Nextcloud is only read and keeps working. Run the import again right before you switch it off: only new and newer
  files are copied, and accounts that already exist are left as they are.
- The copy needs as much free space as the files take. Do not point both apps at the same folder.

## Cloudflare tunnel

Add a public hostname such as `share.example.com` with the service `http://<docker-host>:8086`.
Set `TUNNEL_IP` in `.env` to the address cloudflared connects from.
Do not add the main port, and do not put Cloudflare Access in front if strangers should get in.

What makes that safe:

- The public port has no login, API, WebDAV or settings routes. They answer 404.
- It ignores session cookies, API tokens and proxy login headers, so every visitor is anonymous.
- Shares limited to certain users, or to signed-in users, do not open there. Their links use the main URL.
- Eight wrong share passwords from one address lock that address out of that share for 15 minutes.

`scripts/smoke-public-port.sh` checks this against a real server, and runs before every image is published.

## Sharing

| You want | In the share dialog |
|---|---|
| Someone to download files | a normal share, optionally with a password and an expiry |
| Strangers to upload and see the folder | normal share + allow creating files |
| Strangers to delete too | + allow deleting |
| A drop box where nobody sees the content | share type *upload* |
| Another user of this server | *Only share to certain users*, then pick names |

Set a size limit on every share that accepts uploads.
Quotas per user are set in **Settings > Users**, quotas per folder from the folder's right-click menu.

## Sync when you want it

Create an API token under **Settings > API Tokens**. It is the password for WebDAV; the user name can be anything.

**Computer.** [sync/files-sync](../sync/files-sync) wraps [rclone](https://rclone.org/install/) (1.66 or newer) and runs only when you call it:

```bash
files-sync setup https://files.example.com
files-sync add ~/Documents "My files/Documents"
files-sync                # sync all pairs, both directions
```

`add` merges the two folders. Where they hold different versions of a file, yours stays and the server's is
saved next to it as `name.server`. Later, if a file changed on both sides, the newer one wins and the older one
is kept as `name.conflict1`. If more than half of a folder disappeared, or the hidden `.files-sync` file is
missing on one side, rclone stops and deletes nothing.

**Phone.** Connect the VPN, then use any WebDAV app with `https://files.example.com/dav/My%20files/`.
On Android, FolderSync and Round Sync can sync chosen folders on demand.
The web app can also be installed from the browser menu.

## Updating from upstream

```bash
git fetch upstream && git merge upstream/main
```

The look lives in `frontend/src/css/cloud.css` and the public port in `backend/internal/web/public_listener.go`, so conflicts should be rare.
