# Re-record from the repo root: vhs assets/demo.tape
Output assets/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1060
Set Height 680
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set WindowBar Colorful

Hide
Type "export BASH_SILENCE_DEPRECATION_WARNING=1; source assets/demo/setup.sh >/dev/null 2>&1; clear" Enter
Sleep 6s
Show

# No nab.toml: the release binary for this machine, an older tag (pinned).
Type "gh nab add s00d/logutil@v0.13.2" Sleep 400ms Enter
Sleep 7s
Type `export PATH="$HOME/.nab/bin:$PATH"` Sleep 300ms Enter
Type "logutil --version" Sleep 300ms Enter
Sleep 2s

Hide
Type "clear" Enter
Sleep 500ms
Show

Type "gh nab unpin logutil" Sleep 400ms Enter
Sleep 1.5s
Type "gh nab outdated" Sleep 400ms Enter
Sleep 4s
Type "gh nab up" Sleep 400ms Enter
Sleep 7s
Type "logutil --version" Sleep 300ms Enter
Sleep 2s

Hide
Type "clear" Enter
Sleep 500ms
Show

# What a repo installs on each platform, before installing it.
Type "gh nab check s00d/switchshuttle@app-v2.3.1" Sleep 400ms Enter
Sleep 7s
Type "gh nab ls" Sleep 400ms Enter
Sleep 4s
