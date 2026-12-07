//go:build !windows

package agent

func installedWindowsStorePackages() []string { return nil }

func installedWindowsStorePackageRoot(string) string { return "" }

func readWindowsRegistry(string, string, string) string { return "" }
