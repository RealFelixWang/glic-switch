package cmd

import (
	"testing"
)

func TestExecute(t *testing.T) {
	err := Execute()
	if err != nil {
		t.Errorf("Execute() returned error: %v", err)
	}
}

func TestRootCommandHelp(t *testing.T) {
	rootCmd.SetArgs([]string{"--help"})
	err := Execute()
	if err != nil {
		t.Errorf("--help returned error: %v", err)
	}
}

func TestRootCommandVersion(t *testing.T) {
	rootCmd.SetArgs([]string{"--version"})
	err := Execute()
	if err != nil {
		t.Errorf("--version returned error: %v", err)
	}
}
