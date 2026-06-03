package cmd

import (
	"fmt"
	"os"
	"path/filepath"
)

func runInit(shellName string) {
	binary := "claude-switcher"
	if exe, err := os.Executable(); err == nil {
		binary = exe
	} else if abs, err := filepath.Abs(os.Args[0]); err == nil {
		binary = abs
	}

	if shellName == "powershell" || shellName == "pwsh" {
		printPowerShellInit(binary)
		return
	}
	printPOSIXInit(binary)
}

func printPOSIXInit(binary string) {
	shellFunc := fmt.Sprintf(`cw() {
    local output
    output="$(CW_SHELL=posix command %s "$@")"
    if [ $? -eq 0 ] && [ -n "$output" ]; then
        eval "$output"
    fi
}`, binary)

	fmt.Fprintln(os.Stderr, "# Add to your ~/.zshrc or ~/.bashrc:")
	fmt.Fprintln(os.Stderr, "#   eval \"$(claude-switcher init)\"")
	fmt.Fprintln(os.Stderr)
	fmt.Println(shellFunc)
}

func printPowerShellInit(binary string) {
	shellFunc := fmt.Sprintf(`function cw {
    $env:CW_SHELL = "powershell"
    $output = & %s @args
    $exitCode = $LASTEXITCODE
    Remove-Item Env:CW_SHELL -ErrorAction SilentlyContinue
    if ($exitCode -eq 0 -and $output) {
        Invoke-Expression ($output -join "%s")
    }
}`, binary, "`n")

	fmt.Fprintln(os.Stderr, "# Add to your PowerShell profile:")
	fmt.Fprintln(os.Stderr, "#   claude-switcher init powershell | Out-String | Invoke-Expression")
	fmt.Fprintln(os.Stderr)
	fmt.Println(shellFunc)
}
