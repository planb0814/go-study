package config

type Version struct {
	Major string `yaml:"major" json:"major"`
	Minor string `yaml:"minor" json:"minor"`
	Patch string `yaml:"patch" json:"patch"`
}
