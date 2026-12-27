// Package semanticversion parses and compares versions that follow
// Semantic Versioning 2.0.0 (https://semver.org).
package semanticversion

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Diaszano/gocore/errorsx"
)

var semanticversionRegex = regexp.MustCompile(
	`^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)(?:-(?P<prerelease>(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+(?P<buildmetadata>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`,
)

// Errors returned by [New]. Use errors.Is to check for them.
var (
	// ErrEmpty reports an empty or blank string.
	ErrEmpty = errors.New("semanticversion: is empty")
	// ErrInvalid reports a string that is not valid SemVer, or a number that
	// does not fit in a uint.
	ErrInvalid = errors.New("semanticversion: is invalid")
)

// New parses MAJOR.MINOR.PATCH[-pre][+build], trimming spaces and rejecting a "v" prefix.
// It returns [ErrEmpty] or [ErrInvalid], the latter also when a number overflows uint.
func New(version string) (SemanticVersion, error) {
	version = strings.TrimSpace(version)
	if version == "" {
		return SemanticVersion{}, errorsx.Wrap(ErrEmpty)
	}

	match := semanticversionRegex.FindStringSubmatch(version)
	if match == nil {
		return SemanticVersion{}, errorsx.Errorf("%w: %q", ErrInvalid, version)
	}

	var core [3]uint
	for i, part := range match[1:4] {
		n, err := strconv.ParseUint(part, 10, 0)
		if err != nil {
			return SemanticVersion{}, errorsx.Errorf("%w: %w", ErrInvalid, err)
		}
		core[i] = uint(n)
	}

	return SemanticVersion{
		major:         core[0],
		minor:         core[1],
		patch:         core[2],
		preRelease:    match[4],
		buildMetadata: match[5],
	}, nil
}

// MustNew is like [New] but panics if version cannot be parsed. Use it only for
// versions known to be valid, such as constants; use [New] for external input.
func MustNew(version string) SemanticVersion {
	sv, err := New(version)
	if err != nil {
		panic(err)
	}
	return sv
}

// SemanticVersion is a read-only SemVer 2.0.0 version made by [New]; the zero value is 0.0.0.
// Compare with [SemanticVersion.Compare]: == also takes build metadata into account.
type SemanticVersion struct {
	major         uint
	minor         uint
	patch         uint
	preRelease    string
	buildMetadata string
}

// Major returns the major version (the 1 in 1.2.3).
func (sv SemanticVersion) Major() uint {
	return sv.major
}

// Minor returns the minor version (the 2 in 1.2.3).
func (sv SemanticVersion) Minor() uint {
	return sv.minor
}

// Patch returns the patch version (the 3 in 1.2.3).
func (sv SemanticVersion) Patch() uint {
	return sv.patch
}

// PreRelease returns the pre-release without the "-", or "" if there is none.
func (sv SemanticVersion) PreRelease() string {
	return sv.preRelease
}

// BuildMetadata returns the build metadata without the "+", or "" if there is none.
func (sv SemanticVersion) BuildMetadata() string {
	return sv.buildMetadata
}

// String returns the version in SemVer 2.0.0 form. It implements [fmt.Stringer].
func (sv SemanticVersion) String() string {
	s := fmt.Sprintf("%d.%d.%d", sv.major, sv.minor, sv.patch)
	if sv.preRelease != "" {
		s += "-" + sv.preRelease
	}
	if sv.buildMetadata != "" {
		s += "+" + sv.buildMetadata
	}
	return s
}

// Compare returns -1, 0 or +1 by SemVer 2.0.0 precedence (section 11): a pre-release comes
// before its release, and build metadata is ignored.
func (sv SemanticVersion) Compare(other SemanticVersion) int {
	return cmp.Or(
		cmp.Compare(sv.major, other.major),
		cmp.Compare(sv.minor, other.minor),
		cmp.Compare(sv.patch, other.patch),
		comparePreRelease(sv.preRelease, other.preRelease),
	)
}

func comparePreRelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), compareIdentifier)
}

func compareIdentifier(a, b string) int {
	aNum, bNum := isNumeric(a), isNumeric(b)
	switch {
	case aNum && bNum:
		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
	case aNum:
		return -1
	case bNum:
		return 1
	}
	return strings.Compare(a, b)
}

func isNumeric(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}
