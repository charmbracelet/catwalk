// Package gen provides helpers shared by the provider config generators in
// cmd/.
package gen

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/catwalk/v3/pkg/catwalk"
)

// SetDefaults sets the provider's default large and small models to the first
// ID in each preference list that exists in p.Models.
//
// When no preferred ID exists, it falls back to the first model so the config
// stays valid, and returns an error naming the stale role. Generators should
// still write the config, then exit non-zero, so the scheduled sync goes red
// and someone updates the preference list.
func SetDefaults(p *catwalk.Provider, large, small []string) error {
	if len(p.Models) == 0 {
		return fmt.Errorf("%s: no models, cannot pick defaults", p.ID)
	}

	var stale []string
	pick := func(role string, preferred []string) string {
		for _, id := range preferred {
			if slices.ContainsFunc(p.Models, func(m catwalk.Model) bool { return m.ID == id }) {
				return id
			}
		}
		stale = append(stale, fmt.Sprintf("%s (wanted one of %s)", role, strings.Join(preferred, ", ")))
		return p.Models[0].ID
	}

	p.DefaultLargeModelID = pick("large", large)
	p.DefaultSmallModelID = pick("small", small)

	if len(stale) > 0 {
		return fmt.Errorf(
			"%s: preferred default models missing, fell back to %q / %q: %s",
			p.ID, p.DefaultLargeModelID, p.DefaultSmallModelID, strings.Join(stale, "; "),
		)
	}
	return nil
}
