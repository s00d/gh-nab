# The demo world for demo.tape: a clean HOME, real GitHub repos.
# Usage (from the repo root): source assets/demo/setup.sh
set -e
ROOT="$(pwd)"
go build -o "$ROOT/.build/gh-nab" "$ROOT"
export NAB_BIN="$ROOT/.build/gh-nab"
export GH_TOKEN="$(gh auth token)" # the fake HOME has no gh login
export HOME="$(mktemp -d)/me"
mkdir -p "$HOME" && cd "$HOME"

# In the recording `gh nab` is this binary (no extension install needed).
gh() { if [ "$1" = nab ]; then shift; "$NAB_BIN" "$@"; else command gh "$@"; fi; }
export PS1='\[\e[38;5;141m\]❯\[\e[0m\] '
set +e
