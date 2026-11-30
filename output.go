package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	gitHubOutputEnv = "GITHUB_OUTPUT"
	cacheHitOutput  = "cache-hit"
	appendOnly      = os.O_APPEND | os.O_WRONLY
	unusedFileMode  = os.FileMode(0)
)

func appendOutput(path, name, value string) error {
	file, err := os.OpenFile(path, appendOnly, unusedFileMode)
	if err != nil {
		return err
	}

	return errors.Join(writeOutput(file, name, value), file.Close())
}

func writeOutput(w io.Writer, name, value string) error {
	_, err := fmt.Fprintf(w, "%s=%s\n", name, value)
	return err
}
