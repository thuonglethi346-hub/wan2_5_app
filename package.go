// Package pkg provides basic metadata for wan2_5_app.
//
// Official Website: https://www.wan2-5.app
package pkg

const Version = "0.1.0"
const Website = "https://www.wan2-5.app"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "wan2_5_app",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://www.wan2-5.app.",
	}
}

func GetPlatformURL() string {
	return Website
}
