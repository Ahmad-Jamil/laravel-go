#!/usr/bin/env bash
# Resets the database with demo data and starts the application.
#
#   ./demo.sh             fresh migrations, every seeder, then start Mailpit and the app
#   ./demo.sh --no-start  only reset and seed the database
#
# WARNING: migrate:fresh drops every table in the database named by DATABASE_URL.
set -euo pipefail

cd "$(dirname "$0")"

START=1
[[ "${1:-}" == "--no-start" ]] && START=0

if [[ ! -f .env ]]; then
    cp .env.example .env
    echo "Created .env from .env.example. Set DATABASE_URL in it (MySQL) and run again."
    exit 1
fi

if command -v laravel >/dev/null 2>&1; then
    app() { laravel "$@"; }
else
    app() { go run . "$@"; }
fi

if grep -q '^APP_KEY=$' .env; then
    echo "==> Generating application key"
    app key:generate
fi

if [[ ! -d node_modules ]]; then
    echo "==> Installing frontend dependencies"
    npm install
fi

echo "==> Dropping all tables and running every migration"
app migrate:fresh --force

echo "==> Seeding countries, languages, categories and demo data"
app db:seed --force

cat <<'EOF'

Demo accounts (password for all: Passw0rd-demo)
  admin@example.test      super admin, log in at /admin/login; it asks for a 2FA code after the password:
                          add this TOTP secret to an authenticator app: JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP
  carla@example.test      customer, English, has appointments
  amal@example.test       customer, Arabic (right-to-left)
  giorgos@example.test    customer, Greek
  uri@example.test        unverified account
  nikos@example.test      owner of Papadakis Plumbing (active vendor, has bookings)
  mona@example.test       owner of Mona's Barber Studio (active)
  costas@example.test     owner of Ioannou Electrical (active)
  layla@example.test      owner of Layla Quick Cuts (active)
  yiannis@example.test    owner of a pending vendor
  sara@example.test       owner of a disabled vendor

EOF

if [[ $START -eq 1 ]]; then
    if nc -z 127.0.0.1 1025 2>/dev/null; then
        echo "==> Mailpit is already running, emails at http://localhost:8025"
    elif command -v mailpit >/dev/null 2>&1; then
        echo "==> Starting Mailpit, emails at http://localhost:8025"
        mailpit >/dev/null 2>&1 &
        MAILPIT_PID=$!
        trap 'kill "$MAILPIT_PID" 2>/dev/null' EXIT
    else
        echo "==> Mailpit is not installed (brew install mailpit), emails will not be delivered"
    fi

    echo "==> Starting the app (server, queue worker and Vite) at http://localhost:8000"
    npm run dev
fi
