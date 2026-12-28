#!/usr/bin/env bash
# Starts a built server and checks over real HTTP what the public port exposes.
# Usage: scripts/smoke-public-port.sh <path-to-binary>
set -euo pipefail

binary=$(realpath "${1:?usage: smoke-public-port.sh <path-to-binary>}")
dir=$(mktemp -d)
private=${PRIVATE_PORT:-18095} public=${PUBLIC_PORT:-18096}
main=http://127.0.0.1:$private tunnel=http://127.0.0.1:$public
failed=0

mkdir -p "$dir/files/drop" "$dir/files/secret"
echo "keep out" >"$dir/files/secret/private.txt"
cat >"$dir/config.yaml" <<YAML
http: { port: $private, listen: 127.0.0.1, publicPort: $public, publicListen: 127.0.0.1, publicUrl: "$tunnel" }
server:
  cacheDir: $dir/cache
  database: { path: $dir/db.sqlite }
  sources: [{ path: $dir/files, name: files, config: { defaultEnabled: true } }]
auth: { methods: { password: { enabled: true, minLength: 5, adminUsername: admin, adminPassword: smoke-admin } } }
YAML

(cd "$dir" && exec "$binary" -c config.yaml >server.log 2>&1) &
server=$!
trap 'kill $server 2>/dev/null; wait $server 2>/dev/null; rm -rf "$dir"' EXIT
for _ in $(seq 100); do
  curl -sf "$tunnel/health" >/dev/null && break
  kill -0 $server 2>/dev/null || { cat "$dir/server.log"; exit 1; }
  sleep 0.2
done

check() {
  local name=$1 want=$2 got=$3
  if [ "$got" = "$want" ]; then echo "ok    $name"; else echo "FAIL  $name: want $want, got $got"; failed=1; fi
}
status() { curl -s -o /dev/null -w '%{http_code}' "$@"; }

token=$(curl -s -X POST "$main/api/auth/login?username=admin" -H "X-Password: smoke-admin")
login=(-H "Authorization: Bearer $token" -b "filebrowser_quantum_jwt=$token")
share() {
  curl -s -X POST "$main/api/share" "${login[@]}" -H "Content-Type: application/json" -d "$1" |
    grep -o '"hash":"[^"]*"' | head -1 | cut -d'"' -f4
}

check "admin works on the private port" 200 "$(status "$main/api/users" "${login[@]}")"
for path in / /login /files/ /api/users /api/settings /api/auth/login "/api/resources?path=/&source=files" \
  /dav/files/ /wopi/files/x /swagger/index.html; do
  check "public port hides $path" 404 "$(status "$tunnel$path" "${login[@]}")"
done
check "public port ignores an admin token" 401 "$(status "$tunnel/public/api/users" "${login[@]}")"

api="$tunnel/public/api/resources"
open=$(share '{"path":"/drop/","source":"files","shareType":"normal","allowCreate":true,"allowDelete":true}')
fixed=$(share '{"path":"/drop/","source":"files","shareType":"normal","allowCreate":true}')
readonly_share=$(share '{"path":"/drop/","source":"files","shareType":"normal"}')
inbox=$(share '{"path":"/drop/","source":"files","shareType":"upload","allowCreate":true}')
locked=$(share '{"path":"/drop/","source":"files","shareType":"normal","password":"open sesame"}')
members=$(share '{"path":"/drop/","source":"files","shareType":"normal","allowedUsernames":["admin"]}')

remove() {
  curl -s -o /dev/null -w '%{http_code}' -X DELETE "$api/bulk?hash=$1" -H "Content-Type: application/json" \
    -d '[{"source":"files","path":"/a.txt"}]'
}

check "anonymous opens the share page" 200 "$(status "$tunnel/public/share/$open")"
check "anonymous uploads" 200 "$(status -X POST "$api?hash=$open&path=/a.txt" --data-binary "hello")"
check "upload arrived in the folder" hello "$(cat "$dir/files/drop/a.txt" 2>/dev/null)"
check "upload refused without create" 403 "$(status -X POST "$api?hash=$readonly_share&path=/b.txt" --data-binary x)"
check "delete refused when disabled" 403 "$(remove "$fixed")"
check "file survived" hello "$(cat "$dir/files/drop/a.txt" 2>/dev/null)"
check "path cannot leave the share" keep-out \
  "$(curl -s "$api/download?hash=$open&file=/../secret/private.txt" | grep -q "keep out" && echo leaked || echo keep-out)"
check "upload inbox accepts files" 200 "$(status -X POST "$api?hash=$inbox&path=/c.txt" --data-binary x)"
check "upload inbox hides its content" 404 "$(status "$api?hash=$inbox&path=/")"
check "password share needs the password" 401 "$(status "$api?hash=$locked&path=/")"
check "password share opens with it" 200 "$(status "$api?hash=$locked&path=/" -H "X-SHARE-PASSWORD: open%20sesame")"
check "member share stays private" 403 "$(status "$api?hash=$members&path=/" "${login[@]}")"
check "member share works on the private port" 200 "$(status "$main/public/api/resources?hash=$members&path=/" "${login[@]}")"
check "delete allowed when enabled" 200 "$(remove "$open")"
check "file is gone" gone "$([ -e "$dir/files/drop/a.txt" ] && echo there || echo gone)"

exit $failed
