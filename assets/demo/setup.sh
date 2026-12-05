# Builds the demo world for demo.tape: a fake HOME with two local repos.
# Usage (from the repo root): source assets/demo/setup.sh
set -e
ROOT="$(pwd)"
go build -o "$ROOT/.build/gh-nab" "$ROOT"
export NAB_BIN="$ROOT/.build/gh-nab"
export HOME="$(mktemp -d)/me"
mkdir -p "$HOME" && cd "$HOME"
git config --global user.email demo@example.com
git config --global user.name demo
git config --global init.defaultBranch main
git config --global advice.detachedHead false

# hello: a C program, built from source with make.
mkdir hello && cd hello && git init -q
cat > hello.c <<'C'
#include <stdio.h>
int main(void) { printf("hello from nab " VERSION "\n"); return 0; }
C
printf 'hello: hello.c\n\tcc -O2 -DVERSION=\\"$(VERSION)\\" -o hello hello.c\n' > Makefile
cat > nab.toml <<'T'
bins = ["hello"]

[install.default]
run = ["make VERSION={tag}", "cp hello \"{prefix}/\""]
T
git add -A && git commit -qm "hello" && git tag v1.0.0
cd ..

# suite: two apps in one repo, shipped as tarballs.
mkdir -p assets suite
for app in cli server; do
  printf '#!/bin/sh\necho "%s says hi"\n' "$app" > "assets/suite-$app"
  chmod +x "assets/suite-$app"
  tar -czf "assets/suite-$app.tar.gz" -C assets "suite-$app"
done
cd suite && git init -q
cat > nab.toml <<T
[apps.cli]
bins = ["suite-cli"]
[apps.cli.install.default]
url = "file://$HOME/assets/suite-cli.tar.gz"

[apps.server]
bins = ["suite-server"]
[apps.server.install.default]
url = "file://$HOME/assets/suite-server.tar.gz"
T
git add -A && git commit -qm "suite" && git tag v2.3.0
cd ..

# Publishes hello v1.1.0, for the update scene.
release_hello() {
  (cd "$HOME/hello" && sed -i.bak 's/hello from/hey from/' hello.c && rm hello.c.bak && git commit -qam "v1.1.0" && git tag v1.1.0)
}

# In the recording `gh nab` is this binary (no extension install needed).
gh() { if [ "$1" = nab ]; then shift; "$NAB_BIN" "$@"; else command gh "$@"; fi; }
export PATH="$HOME/.nab/bin:$PATH"
export PS1='\[\e[38;5;141m\]❯\[\e[0m\] '
set +e
