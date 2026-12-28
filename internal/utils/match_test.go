package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMatch(t *testing.T) {
	a := require.New(t)

	tests := []struct {
		Name     string
		Pattern  string
		Path     string
		Expected bool
	}{
		{
			Name:     "1",
			Pattern:  "**",
			Path:     "/this/matches/anything.txt",
			Expected: true,
		},
		{
			Name:     "2",
			Pattern:  "*",
			Path:     "/this/does/not/match.txt",
			Expected: false,
		},
		{
			Name:     "3",
			Pattern:  "**/this/**",
			Path:     "/this/matches.txt",
			Expected: true,
		},
		{
			Name:     "4",
			Pattern:  "**/that/**",
			Path:     "/this/does/not/match.txt",
			Expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			pass, err := GlobstarMatch(tt.Pattern, tt.Path)
			a.NoError(err)
			a.Equal(tt.Expected, pass)
		})
	}
}

func TestValidateGlobstar(t *testing.T) {
	a := require.New(t)
	a.True(ValidateGlobstar("src/**/*.ts"))
	a.False(ValidateGlobstar("src/[unclosed/**"))
}

func TestGlobstarMatchOrdered(t *testing.T) {
	a := require.New(t)
	patterns := []string{
		"foo/**",
		"!foo/not-needed/*.ts",
		"foo/not-needed/keep.ts",
		"bar/**",
	}

	tests := []struct {
		Path     string
		Expected bool
	}{
		{"foo/a.ts", true},
		{"foo/not-needed/drop.ts", false},
		{"foo/not-needed/keep.ts", true},
		{"bar/b.ts", true},
		{"baz/c.ts", false},
	}

	for _, tt := range tests {
		ok, err := GlobstarMatchOrdered(patterns, tt.Path)
		a.NoError(err)
		a.Equal(tt.Expected, ok, tt.Path)
	}

	a.True(ValidateOrderedGlobstar("!foo/not-needed/*.ts"))
	a.False(ValidateOrderedGlobstar("!"))
	a.False(ValidateOrderedGlobstar("!foo/[bad"))
}
