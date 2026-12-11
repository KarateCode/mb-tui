package wwwinc_setup_integration

import (
	setup "example.com/downloader/scripts/setup_integration"
)

func integrationListItems() []string {
	return []string{
		"Catalog import",
		"Customer import",
		"Flag import",
		"Grid import",
		"Sales Rep import",
		"Product import",
		"User import",
	}
}

func environments() []setup.Env {
	return []setup.Env{
		{
			Name:       "Wwwinc NA Staging",
			SshServer:  "wwwinc-stag-na-cf-integration",
			SubFolder:  "US",
			ClientCode: "wwwinc-us",
		},
		{
			Name:       "Wwwinc NA Production",
			SshServer:  "wwwinc-prod-na-cf-integration",
			SubFolder:  "US",
			ClientCode: "wwwinc-us",
		},
		{
			Name:       "Wwwinc EU Staging",
			SshServer:  "wwwinc-stag-eu-cf-integration",
			SubFolder:  "EMEA",
			ClientCode: "wwwinc-emea",
		},
		{
			Name:       "Wwwinc EU Production",
			SshServer:  "wwwinc-prod-eu-cf-integration",
			SubFolder:  "EU",
			ClientCode: "wwwinc-emea",
		},
	}
}
