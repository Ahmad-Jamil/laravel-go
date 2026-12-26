#!/usr/bin/env bash
# Project task runner.
#
#   ./doit.sh unittest             backend tests, then frontend tests
#   ./doit.sh unittest backend     Go: gofmt check, go vet, go test ./...
#   ./doit.sh unittest frontend    lint and format check, then the TypeScript type check
#   ./doit.sh run [options]        reset the database with demo data and start the app (demo.sh)
#
# The frontend has no unit test runner, so its "tests" are the checks that CI runs.
# Browser tests need a build and a database, and have their own command: npm run e2e.
set -euo pipefail

cd "$(dirname "$0")"

usage() {
    sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
}

step() { printf '\n==> %s\n' "$*"; }

backend() {
    step "gofmt"
    local unformatted
    unformatted="$(gofmt -l .)"
    if [[ -n "$unformatted" ]]; then
        echo "These files need gofmt -w:"
        echo "$unformatted"
        return 1
    fi

    step "go vet"
    go vet ./...

    step "go test"
    go test ./... -count=1
}

frontend() {
    if [[ ! -d node_modules ]]; then
        step "npm install"
        npm install
    fi

    step "lint and format (npm run check)"
    npm run check

    step "types (npm run types:check)"
    npm run types:check
}

unittest() {
    case "${1:-all}" in
        backend)  backend ;;
        frontend) frontend ;;
        all)      backend && frontend ;;
        *)        echo "Unknown target '$1'. Use backend or frontend." >&2; usage >&2; return 2 ;;
    esac
}

case "${1:-}" in
    unittest)
        shift
        unittest "${1:-all}"
        step "unittest passed"
        ;;
    run)
        shift
        exec ./demo.sh "$@"
        ;;
    -h|--help|help|"")
        usage
        ;;
    *)
        echo "Unknown command '$1'." >&2
        usage >&2
        exit 2
        ;;
esac
