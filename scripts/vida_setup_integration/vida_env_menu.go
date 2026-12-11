package vida_setup_integration

import (
	setup "example.com/downloader/scripts/setup_integration"
)

func integrationListItems() []string {
	return []string{
		"Product Import",
		"Customer Import",
		"Customer-SalesRep Mapping Import",
		"ATP/Inventory Import",
		"Sales Rep Import",
		"Invoice Import",
		"Historical Orders Import",
		"Order Confirmation Import",
	}
}

// SubFolder is the client folder under /client; region folders live beneath it.
func environments() []setup.Env {
	return []setup.Env{
		{
			Name:      "Vida NA Staging",
			SshServer: "vida-stag-na-cf-integration",
			SubFolder: "vidagroup-staging",
		},
		{
			Name:      "Vida NA Production",
			SshServer: "vida-prod-na-cf-integration",
			SubFolder: "vidagroup-production",
		},
	}
}

func regions() []setup.Region {
	return []setup.Region{
		{Name: "US", Folder: "US", ClientCode: "vidagroup-us"},
		{Name: "Canada", Folder: "CAN", ClientCode: "vidagroup-ca"},
	}
}
