//go:build !darwin && !windows

package dozedesk

func systemCLILocale() string { return "" }
