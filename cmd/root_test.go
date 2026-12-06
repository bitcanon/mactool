package cmd

import "testing"

func TestSetDefaultVersion(t *testing.T) {
	previousBuild, previousVersion := buildVersion, rootCmd.Version
	t.Cleanup(func() {
		buildVersion, rootCmd.Version = previousBuild, previousVersion
	})

	buildVersion = ""
	SetDefaultVersion("1.3.0")
	if rootCmd.Version != "1.3.0" {
		t.Fatalf("default version = %q", rootCmd.Version)
	}
	buildVersion = "v1.3.0"
	rootCmd.Version = buildVersion
	SetDefaultVersion("1.2.0")
	if rootCmd.Version != "v1.3.0" {
		t.Fatalf("linked version overwritten: %q", rootCmd.Version)
	}
}
