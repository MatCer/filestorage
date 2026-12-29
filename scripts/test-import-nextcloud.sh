#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
image=${1:-filestorage:dev}
dir=$(mktemp -d) failed=0
export NEXTCLOUD=import-test-nextcloud FILES=import-test-files

cleanup() {
  docker rm -fv $NEXTCLOUD $FILES >/dev/null 2>&1 || true
  docker run --rm -u 0 -v "$dir:/dir" --entrypoint sh "$image" -c 'rm -rf /dir/*' >/dev/null
  rmdir "$dir"
}
trap cleanup EXIT
check() { if [ "$2" = "$3" ]; then echo "ok    $1"; else echo "FAIL  $1: want '$2', got '$3'"; failed=1; fi; }
occ() { docker exec -u www-data -e OC_PASS=Kj8dPq2sLm1x $NEXTCLOUD php occ "$@" >/dev/null; }

mkdir -p "$dir/nas/users" "$dir/nas/shared" "$dir/data"
docker run -d --name $NEXTCLOUD --entrypoint sh -v /mnt/ncdata nextcloud:32-apache \
  -c 'cp -a /usr/src/nextcloud/. /var/www/html/ && chown -R www-data /var/www/html /mnt/ncdata && touch /ready && sleep 3600' >/dev/null
docker run -d --name $FILES -u "$(id -u):$(id -g)" -v "$PWD/deploy/config.yaml:/config/config.yaml:ro" -v "$dir/data:/data" \
  -v "$dir/nas:/files" -e FILEBROWSER_CONFIG=/config/config.yaml -e "ADMIN_PASSWORD=t%st+ p&ss\"w" \
  -e FILES_URL=http://localhost -e SHARE_URL=http://localhost:8081 -e PROXY_IP=127.0.0.1 -e TUNNEL_IP=127.0.0.1 \
  -e OIDC_ISSUER_URL=http://127.0.0.1:9 "$image" >/dev/null
for _ in $(seq 100); do docker exec $NEXTCLOUD test -e /ready && docker exec $FILES curl -sf http://localhost/health >/dev/null && break; sleep 0.5; done

occ maintenance:install --database sqlite --admin-user admin --admin-pass Kj8dPq2sLm1x --data-dir /mnt/ncdata
for user in katka jano "old user@example.com"; do occ user:add --password-from-env "$user"; done
occ user:setting katka files quota "5 GB"
occ user:disable "old user@example.com"
docker exec -u www-data $NEXTCLOUD sh -ec '
  cd /mnt/ncdata; mkdir -p "katka/files/Leto 2024/žlté" katka/files/Prázdny katka/files_trashbin/files jano/files admin/files
  echo pláž >"katka/files/Leto 2024/žlté/kôň.txt"; touch -d "2023-05-06 12:00" "katka/files/Leto 2024/žlté/kôň.txt"
  echo old >katka/files/note.txt; touch -d 2024-01-01 katka/files/note.txt; echo t >katka/files_trashbin/files/t; echo j >jano/files/j.txt'

users=$dir/nas/users
plan=$(deploy/import-nextcloud)
check "the plan changes nothing" "" "$(ls "$users")"
check "the local admin account is protected" 1 "$(grep -c 'use --as admin=' <<<"$plan")"
check "the import succeeds" Done. "$(deploy/import-nextcloud --go --as admin=martin --skip jano 2>&1 | tail -1)"
check "chosen users only" "katka martin" "$(ls "$users" | xargs)"
check "nested file with diacritics" pláž "$(cat "$users/katka/Leto 2024/žlté/kôň.txt")"
check "modification time" 2023-05-06 "$(date -r "$users/katka/Leto 2024/žlté/kôň.txt" +%F)"
check "empty folder" yes "$([ -d "$users/katka/Prázdny" ] && echo yes)"
check "files belong to the app user" "$(id -u)" "$(stat -c %u "$users/katka/note.txt")"
account=$(docker exec $FILES sh -c 'p=$(printf %s "$ADMIN_PASSWORD" | od -An -v -tx1 | tr -d "\n" | sed "s/ /%/g")
  t=$(curl -s -X POST "http://localhost/api/auth/login?username=admin" -H "X-Password: $p")
  curl -s "http://localhost/api/users?username=katka" -H "Authorization: Bearer $t"')
check "quota" 1 "$(grep -c '"limitBytes":5368709120' <<<"$account")"
check "SSO account" 1 "$(grep -c '"loginMethod":"oidc"' <<<"$account")"

echo "edited in the new app" >"$users/katka/note.txt"
docker exec -u www-data $NEXTCLOUD sh -c 'echo late | tee /mnt/ncdata/katka/files/late.txt >/mnt/ncdata/admin/files/late.txt'
docker exec $FILES sh -ec 'p=$(printf %s "$ADMIN_PASSWORD" | od -An -v -tx1 | tr -d "\n" | sed "s/ /%/g")
  t=$(curl -s -X POST "http://localhost/api/auth/login?username=admin" -H "X-Password: $p")
  curl -sf -X PATCH http://localhost/api/users -H "Authorization: Bearer $t" -H "X-Password: $p" -H "Content-Type: application/json" \
    -d "{\"which\":[\"permissions\"],\"data\":{\"username\":\"martin\",\"permissions\":{\"admin\":true,\"share\":true,\"api\":true}}}"' >/dev/null
deploy/import-nextcloud --go --as admin=martin >/dev/null 2>&1
check "second run adds new files" late "$(cat "$users/katka/late.txt")"
check "second run updates an administrator with a home folder" late "$(cat "$users/martin/late.txt" 2>/dev/null)"
check "second run keeps newer edits" "edited in the new app" "$(cat "$users/katka/note.txt")"
check "second run adds the skipped user" j "$(cat "$users/jano/j.txt")"

exit $failed
