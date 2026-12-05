# Re-record from the repo root: vhs assets/demo.tape
Output assets/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1060
Set Height 640
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set WindowBar Colorful

Hide
Type "export BASH_SILENCE_DEPRECATION_WARNING=1; source assets/demo/setup.sh >/dev/null 2>&1; clear" Enter
Sleep 4s
Show

Type "gh nab add ./hello" Sleep 400ms Enter
Sleep 4s
Type "hello" Sleep 300ms Enter
Sleep 1.5s

Hide
Type "release_hello; clear" Enter
Sleep 1s
Show

Type "gh nab outdated" Sleep 400ms Enter
Sleep 2.5s
Type "gh nab up" Sleep 400ms Enter
Sleep 4s
Type "hello" Sleep 300ms Enter
Sleep 1.5s

Hide
Type "clear" Enter
Sleep 500ms
Show

Type "gh nab add ./suite -a cli" Sleep 400ms Enter
Sleep 3s
Type "gh nab ls" Sleep 400ms Enter
Sleep 4s
