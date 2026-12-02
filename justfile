# Advent of Code helpers. Days are zero-padded: `just new 3` -> 2026/day03
# Override the year with: just year=2025 <recipe> ...
year := "2026"

_dir day:
    @printf '%s/day%02d' {{year}} {{day}}

default:
    @just --list

# scaffold a day from the template, then fetch its input
new day:
    #!/usr/bin/env bash
    set -euo pipefail
    dir=$(just year={{year}} _dir {{day}})
    if [ -e "$dir/main.go" ]; then echo "$dir/main.go already exists"; exit 1; fi
    mkdir -p "$dir"
    cp -n {{year}}/.template/*.go "$dir/"
    touch "$dir/input_sample"
    [ -f "$dir/README.md" ] || printf '# Day %d\n\nhttps://adventofcode.com/{{year}}/day/%d\n' {{day}} {{day}} > "$dir/README.md"
    echo "created $dir"
    just year={{year}} fetch {{day}} || echo "(input not fetched; set AOC_SESSION and run: just fetch {{day}})"

# download puzzle input (needs AOC_SESSION env var or ~/.config/aoc/session)
fetch day:
    #!/usr/bin/env bash
    set -euo pipefail
    dir=$(just year={{year}} _dir {{day}})
    session="${AOC_SESSION:-$(cat ~/.config/aoc/session 2>/dev/null || true)}"
    [ -n "$session" ] || { echo "no session cookie: set AOC_SESSION or write it to ~/.config/aoc/session"; exit 1; }
    [ -s "$dir/input" ] && { echo "$dir/input already exists"; exit 0; }
    mkdir -p "$dir"
    curl -fsS --cookie "session=$session" \
        -A "github.com/corymurphy/adventofcode via curl" \
        -o "$dir/input" "https://adventofcode.com/{{year}}/day/{{day}}/input"
    echo "fetched $dir/input ($(wc -l < "$dir/input") lines)"

# run a day against input_sample (or pass file=input)
run day file="input_sample":
    cd "$(just year={{year}} _dir {{day}})" && go run . {{file}}

# run a day's tests
test day:
    cd "$(just year={{year}} _dir {{day}})" && go test -v .

# open the puzzle in the browser
open day:
    xdg-open "https://adventofcode.com/{{year}}/day/{{day}}"
