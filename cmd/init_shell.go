package cmd

import (
	"fmt"
	"os"
	"path/filepath"
)

func runInit() {
	binary := "claude-switcher"
	if exe, err := os.Executable(); err == nil {
		binary = exe
	} else if abs, err := filepath.Abs(os.Args[0]); err == nil {
		binary = abs
	}

	shellFunc := fmt.Sprintf(`cw() {
    local output
    output="$(command %s "$@")"
    if [ $? -eq 0 ] && [ -n "$output" ]; then
        eval "$output"
    fi
}`, binary)

	fmt.Fprintln(os.Stderr, "# Add to your ~/.zshrc or ~/.bashrc:")
	fmt.Fprintln(os.Stderr, "#   eval \"$(claude-switcher init)\"")
	fmt.Fprintln(os.Stderr)
	fmt.Println(shellFunc)
}
