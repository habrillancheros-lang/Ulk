# demo.tape — ulk installer demo
# brew install vhs && vhs demo.tape
# Output: docs/demo.gif

Output docs/demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 1200
Set Height 700
Set Theme "Catppuccin Mocha"
Set Padding 20

Type "./install.sh --help"
Enter
Sleep 2s

Type "./install.sh --status"
Enter
Sleep 3s

Type "./install.sh --check"
Enter
Sleep 3s

Type "./install.sh --dry-run"
Enter
Sleep 4s
