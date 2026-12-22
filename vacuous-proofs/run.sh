#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
work=$(mktemp -d)
echo "Logs and generated crates: $work"
export XDG_CACHE_HOME="$work/cache"
for name in empty singleton caller valid empty_correct singleton_correct; do
    mkdir "$work/$name"
    cp -R src proofs "$work/$name/"
    file="$work/$name/src/main.rt"
    case $name in
        singleton|valid|singleton_correct) sed -i 's/x < 100/x < 101/' "$file" ;;
    esac
    case $name in
        caller|valid) sed -i 's/fn main() {}/fn main() { let _ = answer(100); }/' "$file" ;;
    esac
    case $name in
        valid|*_correct) sed -i 's/^    0$/    42/' "$file" ;;
    esac
    status=0
    "${RATTLE_HOME:-$HOME/.rattle}/bin/rattle-run" --proved --release --build-only --name vacuity "$work/$name" >"$work/$name.log" 2>&1 || status=$?
    echo "$name exit=$status"
    case $name in
        singleton) expected='goal returns,.*result = 0' ;;
        caller) expected='goal answer-requires-clause-upper,.*x = 100' ;;
        *) expected='' ;;
    esac
    if [[ -n $expected ]]; then
        if [[ $status != 1 ]] || ! grep -E "$expected" "$work/$name.log"; then
            cat "$work/$name.log"
            exit 1
        fi
    elif [[ $status != 0 ]]; then
        cat "$work/$name.log"
        exit 1
    fi
done
