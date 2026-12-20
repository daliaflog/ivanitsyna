package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// mergeEnv применяет изменения к исходному набору переменных окружения.
func mergeEnv(base []string, env Environment) []string {
	result := make([]string, 0, len(base)+len(env))

	for _, pair := range base {
		key, _, _ := strings.Cut(pair, "=")
		if _, ok := env[key]; !ok {
			result = append(result, pair)
		}
	}

	for key, v := range env {
		if !v.NeedRemove {
			result = append(result, key+"="+v.Value)
		}
	}

	return result
}

// RunCmd runs a command + arguments (cmd) with environment variables from env.
func RunCmd(cmd []string, env Environment) (returnCode int) {
	if len(cmd) == 0 {
		return 1
	}

	child := exec.Command(cmd[0], cmd[1:]...) // #nosec G204 -- envdir runs the caller-selected executable directly.
	child.Env = mergeEnv(os.Environ(), env)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := child.Run(); err != nil && child.ProcessState == nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return child.ProcessState.ExitCode()
}
