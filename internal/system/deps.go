package system

import (
	"fmt"
	"os/exec"
)

// Dependency represents a required CLI tool.
type Dependency struct {
	Name        string
	BrewPackage string
	Installed   bool
}

// CheckDeps checks if required CLI tools are installed.
func CheckDeps() []Dependency {
	deps := []Dependency{
		{Name: "brightness", BrewPackage: "brightness"},
		{Name: "ddcctl", BrewPackage: "ddcctl"},
	}
	for i := range deps {
		_, err := exec.LookPath(deps[i].Name)
		deps[i].Installed = err == nil
	}
	return deps
}

// HasBrew returns true if Homebrew is installed.
func HasBrew() bool {
	_, err := exec.LookPath("brew")
	return err == nil
}

// InstallDep installs a dependency via Homebrew. Returns combined output and error.
func InstallDep(brewPackage string) (string, error) {
	out, err := exec.Command("brew", "install", brewPackage).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("brew install %s: %w", brewPackage, err)
	}
	return string(out), nil
}
