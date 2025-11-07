package types

type PackageRequirement struct {
	Name string `json:"name"`
	Ver  string `json:"ver,omitempty"`
}

type PackagesConfig struct {
	Packages []PackageRequirement `json:"packages"`
}
