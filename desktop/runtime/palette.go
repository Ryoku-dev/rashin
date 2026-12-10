package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var matugenRoleKeys = [][2]string{
	{"surface", "surface"},
	{"surface_variant", "surfaceVariant"},
	{"surface_container_lowest", "surfaceContainerLowest"},
	{"surface_container_low", "surfaceContainerLow"},
	{"surface_container", "surfaceContainer"},
	{"surface_container_high", "surfaceContainerHigh"},
	{"surface_container_highest", "surfaceContainerHighest"},
	{"inverse_surface", "inverseSurface"},
	{"inverse_on_surface", "inverseOnSurface"},
	{"surface_tint", "surfaceTint"},
	{"primary", "primary"},
	{"primary_container", "primaryContainer"},
	{"secondary", "secondary"},
	{"secondary_container", "secondaryContainer"},
	{"tertiary", "tertiary"},
	{"tertiary_container", "tertiaryContainer"},
	{"error", "error"},
	{"error_container", "errorContainer"},
	{"outline", "outline"},
	{"outline_variant", "outlineVariant"},
	{"on_surface", "onSurface"},
	{"on_surface_variant", "onSurfaceVariant"},
	{"on_primary", "onPrimary"},
	{"on_primary_container", "onPrimaryContainer"},
	{"on_secondary", "onSecondary"},
	{"on_secondary_container", "onSecondaryContainer"},
	{"on_tertiary", "onTertiary"},
	{"on_tertiary_container", "onTertiaryContainer"},
	{"on_error", "onError"},
	{"on_error_container", "onErrorContainer"},
	{"shadow", "shadow"},
	{"scrim", "scrim"},
}

func staticPaletteMode(shell map[string]string) string {
	if l, ok := hexLuma(shell["surface"]); ok && l >= 0.5 {
		return "light"
	}
	return "dark"
}

func hexLuma(hex string) (float64, bool) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) != 6 {
		return 0, false
	}
	v, err := strconv.ParseInt(h, 16, 64)
	if err != nil {
		return 0, false
	}
	r := float64((v >> 16) & 0xff)
	g := float64((v >> 8) & 0xff)
	b := float64(v & 0xff)
	return (0.299*r + 0.587*g + 0.114*b) / 255.0, true
}

func matugenColorsPath() string {
	dir := os.Getenv("XDG_CACHE_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".cache")
	}
	return filepath.Join(dir, "ryoku", "colors.json")
}
