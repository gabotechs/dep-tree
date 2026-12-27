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
