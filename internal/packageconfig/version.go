package packageconfig

import (
	"fmt"
	"strconv"
	"strings"
)

/*
VersionRange selects a closed minimum and open maximum host-interface release.
*/
type VersionRange struct {
	/* MinInclusive is the first supported major.minor.patch host API version. */
	MinInclusive string `json:"minInclusive"`
	/* MaxExclusive is the first unsupported major.minor.patch host API version. */
	MaxExclusive string `json:"maxExclusive"`
}

/*
releaseVersion holds three platform-independent nonnegative release components.
*/
type releaseVersion [3]uint64

/*
parseReleaseVersion rejects selectors, prereleases and non-integer components.
*/
func parseReleaseVersion(value string) (releaseVersion, error) {
	var result releaseVersion
	parts := strings.Split(value, ".")
	if len(parts) != len(result) {
		return result, fmt.Errorf("version %q must be a fixed major.minor.patch release", value)
	}
	for index, part := range parts {
		if part == "" {
			return result, fmt.Errorf("version %q has an empty release component", value)
		}
		for _, character := range part {
			if character < '0' || character > '9' {
				return result, fmt.Errorf("version %q must contain only integer release components", value)
			}
		}
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return result, fmt.Errorf("version %q has an unsupported release component: %w", value, err)
		}
		result[index] = number
	}
	return result, nil
}

/*
compareRelease compares numeric release components without string ordering.
*/
func compareRelease(left, right releaseVersion) int {
	for index := range left {
		if left[index] < right[index] {
			return -1
		}
		if left[index] > right[index] {
			return 1
		}
	}
	return 0
}

/*
bounds checks a nonempty compatibility interval and returns its parsed limits.
*/
func (r VersionRange) bounds() (releaseVersion, releaseVersion, error) {
	minimum, err := parseReleaseVersion(r.MinInclusive)
	if err != nil {
		return minimum, releaseVersion{}, fmt.Errorf("hostApi.minInclusive: %w", err)
	}
	maximum, err := parseReleaseVersion(r.MaxExclusive)
	if err != nil {
		return minimum, maximum, fmt.Errorf("hostApi.maxExclusive: %w", err)
	}
	if compareRelease(minimum, maximum) >= 0 {
		return minimum, maximum, fmt.Errorf("hostApi range must have minInclusive less than maxExclusive")
	}
	return minimum, maximum, nil
}
