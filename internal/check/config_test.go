package check

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfig_Check(t *testing.T) {
	a := require.New(t)

	tests := []struct {
		Name   string
		Config Config
		From   string
		To     string
		Passes bool
	}{
		{
			Name: "white list passes",
			Config: Config{
				WhiteList: map[string]WhiteListEntries{
					"white": {To: []string{"**pass**"}},
				},
			},
			From:   "white",
			To:     "this is going to pass",
			Passes: true,
		},
		{
			Name: "white list fails",
			Config: Config{
				WhiteList: map[string]WhiteListEntries{
					"white": {To: []string{"**pass**"}},
				},
			},
			From:   "white",
			To:     "this doesn't",
			Passes: false,
		},
		{
			Name: "black list passes",
			Config: Config{
				BlackList: map[string][]BlackListEntry{
					"black": {{To: "**fail**"}},
				},
			},
			From:   "black",
			To:     "this is going to pass",
			Passes: true,
		},
		{
			Name: "black list fails",
			Config: Config{
				BlackList: map[string][]BlackListEntry{
					"black": {{To: "**fail**"}},
				},
			},
			From:   "black",
			To:     "this is going to fail",
			Passes: false,
		},
		{
			Name: "this should never pass",
			Config: Config{
				BlackList: map[string][]BlackListEntry{
					"**": {{To: "**"}},
				},
			},
			From:   "black",
			To:     "this is going to fail",
			Passes: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			pass, _, err := tt.Config.Check(tt.From, tt.To)
			a.NoError(err)
			a.Equal(tt.Passes, pass)
		})
	}
}

func TestConfig_Check_OverlappingRules(t *testing.T) {
	tests := []struct {
		Name   string
		Config Config
		From   string
		To     string
		Passes bool
		Reason string
	}{
		{
			Name: "overlapping allow fails when any matching rule rejects",
			Config: Config{
				WhiteList: map[string]WhiteListEntries{
					"src/**":        {To: []string{"src/**"}, Reason: "src only"},
					"src/domain/**": {To: []string{"src/domain/**"}, Reason: "domain only"},
				},
			},
			From:   "src/domain/a.ts",
			To:     "src/ui/b.ts",
			Passes: false,
			Reason: "domain only",
		},
		{
			Name: "overlapping allow passes when all matching rules allow",
			Config: Config{
				WhiteList: map[string]WhiteListEntries{
					"src/**":        {To: []string{"src/**"}, Reason: "src only"},
					"src/domain/**": {To: []string{"src/domain/**"}, Reason: "domain only"},
				},
			},
			From:   "src/domain/a.ts",
			To:     "src/domain/b.ts",
			Passes: true,
		},
		{
			Name: "overlapping allow failing rules report deterministic reason",
			Config: Config{
				WhiteList: map[string]WhiteListEntries{
					"src/**":        {To: []string{"src/shared/**"}, Reason: "src only shared"},
					"src/domain/**": {To: []string{"src/domain/**"}, Reason: "domain only"},
				},
			},
			From:   "src/domain/a.ts",
			To:     "other/x.ts",
			Passes: false,
			Reason: "src only shared",
		},
		{
			Name: "overlapping deny rules report deterministic reason",
			Config: Config{
				BlackList: map[string][]BlackListEntry{
					"src/**":        {{To: "other/**", Reason: "no other from src"}},
					"src/domain/**": {{To: "other/**", Reason: "no other from domain"}},
				},
			},
			From:   "src/domain/a.ts",
			To:     "other/x.ts",
			Passes: false,
			Reason: "no other from src",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			for range 20 {
				pass, reason, err := tt.Config.Check(tt.From, tt.To)
				a.NoError(err)
				a.Equal(tt.Passes, pass)
				a.Equal(tt.Reason, reason)
			}
		})
	}
}

func TestConfig_Init_Aliases(t *testing.T) {
	t.Run("expands aliases on allow and deny keys", func(t *testing.T) {
		a := require.New(t)
		cfg := Config{
			Aliases: map[string][]string{
				"domain": {"src/users/**", "src/products/**"},
				"common": {"src/common/**"},
			},
			WhiteList: map[string]WhiteListEntries{
				"domain": {To: []string{"common"}, Reason: "domain only common"},
			},
			BlackList: map[string][]BlackListEntry{
				"domain": {{To: "src/api/**", Reason: "no api"}},
			},
		}
		a.NoError(cfg.Init(""))

		pass, reason, err := cfg.Check("src/users/a.ts", "src/other/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("domain only common", reason)

		pass, reason, err = cfg.Check("src/products/a.ts", "src/api/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("no api", reason)

		pass, _, err = cfg.Check("src/products/a.ts", "src/common/b.ts")
		a.NoError(err)
		a.True(pass)
	})

	t.Run("expands nested aliases and shared diamond references", func(t *testing.T) {
		a := require.New(t)
		cfg := Config{
			Aliases: map[string][]string{
				"base":    {"src/base/**"},
				"helpers": {"src/helpers/**", "base"},
				"utils":   {"src/utils/**", "base"},
				"common":  {"helpers", "utils"},
			},
			WhiteList: map[string]WhiteListEntries{
				"src/app/**": {To: []string{"common"}},
			},
		}
		a.NoError(cfg.Init(""))

		for _, to := range []string{"src/helpers/b.ts", "src/utils/b.ts", "src/base/b.ts"} {
			pass, _, err := cfg.Check("src/app/a.ts", to)
			a.NoError(err)
			a.True(pass)
		}
	})

	t.Run("merges rules when alias and direct key expand to the same pattern", func(t *testing.T) {
		a := require.New(t)
		cfg := Config{
			Aliases: map[string][]string{
				"domain": {"src/users/**", "src/products/**"},
			},
			WhiteList: map[string]WhiteListEntries{
				"domain":       {To: []string{"domain", "src/common/**"}, Reason: "domain boundary"},
				"src/users/**": {To: []string{"src/users/**", "src/common/**"}, Reason: "users isolated"},
			},
			BlackList: map[string][]BlackListEntry{
				"domain":       {{To: "src/api/**", Reason: "no api"}},
				"src/users/**": {{To: "src/legacy/**", Reason: "no legacy"}},
			},
		}
		a.NoError(cfg.Init(""))

		// Fails the stricter users allow rule even though domain allows src/products/**.
		pass, reason, err := cfg.Check("src/users/a.ts", "src/products/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("users isolated", reason)

		// Fails the domain allow rule on src/users/** too.
		pass, reason, err = cfg.Check("src/users/a.ts", "src/other/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("domain boundary", reason)

		// Both merged deny rules apply to src/users/**.
		pass, reason, err = cfg.Check("src/users/a.ts", "src/api/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("no api", reason)

		pass, reason, err = cfg.Check("src/users/a.ts", "src/legacy/b.ts")
		a.NoError(err)
		a.False(pass)
		a.Equal("no legacy", reason)
	})

	t.Run("rejects circular aliases", func(t *testing.T) {
		a := require.New(t)

		selfCycle := Config{
			Aliases: map[string][]string{"a": {"a"}},
		}
		a.ErrorContains(selfCycle.Init(""), "circular alias reference: a -> a")

		indirectCycle := Config{
			Aliases: map[string][]string{
				"a": {"b"},
				"b": {"c"},
				"c": {"a"},
			},
		}
		a.ErrorContains(indirectCycle.Init(""), "circular alias reference: a -> b -> c -> a")
	})
}
