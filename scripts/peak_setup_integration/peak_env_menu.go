package peak_setup_integration

import (
	setup "example.com/downloader/scripts/setup_integration"
)

func integrationListItems() []string {
	return []string{
		"Product Import",
		"Customer Import",
		"Inventory Import",
		"SalesRep Import",
		"BG/BHC import",
		"SalesOrg/PoType Import",
	}
}

func environments() []setup.Env {
	return []setup.Env{
		{
			Name:       "Bauer EU Staging",
			SshServer:  "bauer-stag-eu-cf-integration",
			SubFolder:  "EU",
			ClientCode: "bauer-eu",
		},
		{
			Name:       "Bauer EU Production",
			SshServer:  "bauer-prod-eu-cf-integration",
			SubFolder:  "EU",
			ClientCode: "bauer-eu",
		},
		{
			Name:       "Bauer NA Staging",
			SshServer:  "bauer-stag-na-cf-integration",
			SubFolder:  "NA",
			ClientCode: "bauer-na",
		},
		{
			Name:       "Bauer NA Production",
			SshServer:  "bauer-prod-na-cf-integration",
			SubFolder:  "NA",
			ClientCode: "bauer-na",
		},
		{
			Name:       "Cascade NA Staging",
			SshServer:  "cascade-stag-na-cf-integration",
			SubFolder:  "NA",
			ClientCode: "cascade-na",
		},
		{
			Name:       "Cascade NA Production",
			SshServer:  "cascade-prod-na-cf-integration",
			SubFolder:  "NA",
			ClientCode: "cascade-na",
		},
	}
}
