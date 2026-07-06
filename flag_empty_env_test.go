package cli

import (
	"flag"
	"os"
	"testing"
)

func TestStringFlag_EmptyEnvVarRespect(t *testing.T) {
	defer os.Clearenv()

	// 1. Test when Env Var is explicitly empty
	os.Setenv("TEST_EMPTY_VAR", "")
	f := &StringFlag{
		Name:    "test-flag",
		EnvVars: []string{"TEST_EMPTY_VAR"},
		Value:   "default-value",
	}

	set := flag.NewFlagSet("test", flag.ContinueOnError)
	_ = f.Apply(set)

	// Parse with empty arguments to trigger env var evaluation
	err := set.Parse([]string{})
	if err != nil {
		t.Fatal(err)
	}

	// The value should be empty, NOT "default-value"
	if set.Lookup("test-flag").Value.String() != "" {
		t.Errorf("expected empty string, got %q", set.Lookup("test-flag").Value.String())
	}

	// 2. Test when Env Var is completely unset
	os.Unsetenv("TEST_EMPTY_VAR")
	f2 := &StringFlag{
		Name:    "test-flag-unset",
		EnvVars: []string{"TEST_EMPTY_VAR"},
		Value:   "default-value",
	}

	set2 := flag.NewFlagSet("test2", flag.ContinueOnError)
	_ = f2.Apply(set2)
	_ = set2.Parse([]string{})

	// The value should fall back to "default-value"
	if set2.Lookup("test-flag-unset").Value.String() != "default-value" {
		t.Errorf("expected 'default-value', got %q", set2.Lookup("test-flag-unset").Value.String())
	}
}
