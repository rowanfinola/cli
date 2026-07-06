package cli

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
)

const (
	defaultPlaceholder = "value"
)

// Flag is a common interface related to parsing flags in cli.
// For more advanced use cases, Author, Email, and Usage can be
// used to fit the needs of the project.
type Flag interface {
	fmt.Stringer
	// Apply Value to CLI value set
	Apply(*flag.FlagSet) error
	// Names returns the names of the flag
	Names() []string
	// IsSet returns whether the flag has been set or not
	IsSet() bool
}

type RequiredFlag interface {
	Flag
	IsRequired() bool
}

type VisibleFlag interface {
	Flag
	IsVisible() bool
}

type DocGenerationFlag interface {
	Flag
	GetUsage() string
	GetEnvVars() []string
	GetValue() string
	GetDefaultText() string
}

type DocGenerationMultiValueFlag interface {
	DocGenerationFlag
	IsMultiValueFlag() bool
}

type CountableFlag interface {
	Flag
	Count() int
}

func flagNames(f Flag) []string {
	return f.Names()
}

func flagVisibility(f Flag) bool {
	if vf, ok := f.(VisibleFlag); ok {
		return vf.IsVisible()
	}
	return true
}

func flagValue(f Flag) string {
	if gf, ok := f.(DocGenerationFlag); ok {
		return gf.GetValue()
	}
	return ""
}

func flagDefaultText(f Flag) string {
	if gf, ok := f.(DocGenerationFlag); ok {
		return gf.GetDefaultText()
	}
	return ""
}

func flagEnvVars(f Flag) []string {
	if gf, ok := f.(DocGenerationFlag); ok {
		return gf.GetEnvVars()
	}
	return nil
}

func flagRequired(f Flag) bool {
	if rf, ok := f.(RequiredFlag); ok {
		return rf.IsRequired()
	}
	return false
}

func flagIsMultiValue(f Flag) bool {
	if mvf, ok := f.(DocGenerationMultiValueFlag); ok {
		return mvf.IsMultiValueFlag()
	}
	return false
}

func flagCount(f Flag) int {
	if cf, ok := f.(CountableFlag); ok {
		return cf.Count()
	}
	return 0
}

func flagEnvVal(envVars []string) (string, bool) {
	for _, envVar := range envVars {
		if val, ok := os.LookupEnv(envVar); ok {
			return val, true
		}
	}
	return "", false
}

func flagString(f Flag) string {
	return f.String()
}

func hasFlag(flags []Flag, fl Flag) bool {
	for _, f := range flags {
		if f == fl {
			return true
		}
	}
	return false
}

func flagHasBeenSet(f Flag) bool {
	return f.IsSet()
}

func visibleFlags(flags []Flag) []Flag {
	var visible []Flag
	for _, f := range flags {
		if flagVisibility(f) {
			visible = append(visible, f)
		}
	}
	return visible
}

func prefixFor(name string) string {
	if len(name) == 1 {
		return "-"
	}
	return "--"
}
