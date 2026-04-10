# ulk — Demo GIF via VHS (github.com/charmbracelet/vhs)
#
# Prérequis:
#   brew install vhs
#   brew install ffmpeg
#   go build -o bin/ulk ./cmd/ulk
#
# Générer le GIF:
#   vhs demo.tape

Output demo.gif

Require ulk

Set Shell zsh
Set FontSize 14
Set Width 900
Set Height 600
Set Theme "Catppuccin Mocha"
Set TypingSpeed 50ms
Set PlaybackSpeed 1

# Intro
Sleep 1s
Type "# ulk — AI Development Toolkit"
Sleep 1s
Enter

# Help
Sleep 500ms
Type "ulk --help"
Enter
Sleep 2s

# Install check
Sleep 500ms
Type "ulk check"
Enter
Sleep 3s

# Verify
Sleep 500ms
Type "ulk verify"
Enter
Sleep 4s

# Install (dry-run style - just show the start)
Sleep 500ms
Type "# Installation complète :"
Enter
Sleep 500ms
Type "ulk install --with-teams"
Sleep 2s
