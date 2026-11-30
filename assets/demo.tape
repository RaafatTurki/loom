# loom showcase — render from the repo root with: vhs assets/demo.tape
Output assets/demo.gif

Set Shell bash
Set FontFamily "CommitMono Nerd Font Mono"
Set FontSize 16
Set Width 1280
Set Height 720
Set Padding 16
Set Framerate 30
Set TypingSpeed 90ms
Set Theme { "name": "loom", "background": "#0a0a0a", "foreground": "#d4d4d4", "cursor": "#a78bfa", "selection": "#2a2a3a", "black": "#0a0a0a", "red": "#f87171", "green": "#4ade80", "yellow": "#fbbf24", "blue": "#60a5fa", "magenta": "#a78bfa", "cyan": "#67e8f9", "white": "#d4d4d4", "brightBlack": "#6b6b6b", "brightRed": "#fca5a5", "brightGreen": "#86efac", "brightYellow": "#fde68a", "brightBlue": "#93c5fd", "brightMagenta": "#c4b5fd", "brightCyan": "#a5f3fc", "brightWhite": "#ffffff" }

Hide
Type "clear" Enter
Type "loom" Enter
Sleep 2s
Show

# Library
Sleep 2s
Down@400ms 3
Sleep 600ms
Up@400ms 2
Sleep 800ms

# Launch sheet: every flag explained
Enter
Sleep 2.5s
Down@500ms 2
Sleep 1s
Right
Sleep 1.2s
Right
Sleep 1.5s
Left@300ms 2
Sleep 600ms
Down@400ms 3
Sleep 1.5s
Up@200ms 5
Sleep 600ms

# Run it, watch the server come up
Type "r"
Sleep 1s
Type "3"
Sleep 5s

# Discover
Type "2"
Sleep 4s
Down@250ms 5
Sleep 800ms
Type "/"
Sleep 400ms
Type "gemma"
Sleep 400ms
Enter
Sleep 3.5s

# Quant picker: what fits on the GPU
Enter
Sleep 3s
Down@180ms 11
Sleep 2.5s
Escape
Sleep 800ms

# Doctor
Type "4"
Sleep 3.5s

# Back to Activity, then quit
Type "3"
Sleep 3s
Hide
Type "q"
Sleep 1s
Type "y"
Sleep 1s
