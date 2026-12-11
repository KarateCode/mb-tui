package wwwinc_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func getRequestedFileExtensions(choice string) []string {
	if choice == "User import" {
		return []string{
			"CUSTOMERSECURITY",
			"SALESREPSECURITY",
			"CSR",
			"CUS",
			"SRM",
		}
	} else if choice == "Catalog import" {
		return []string{
			"CATALOGLANG",
			"CATALOG",
			"CATALOGITM",
			"CAT",
			"CATITM",
			"CUSTOMERSECURITY",
			"BRANDMASTER",
			"FLC",
			"FLG",
		}
	} else if choice == "Customer import" {
		return []string{
			"CATALOG",
			"CATALOGCUS",
			"CSH",
			"BRANDMASTER",
			"CUSTOMERSECURITY",
			"CUS",
			"SALESREPSECURITY",
			"ITE",
		}
	} else if choice == "Flag import" {
		return []string{
			"FLG",
			"BRANDMASTER",
		}
	} else if choice == "Grid import" {
		return []string{
			"ITE",
			"BRANDMASTER",
			"MGR",
		}
	} else if choice == "Product import" {
		return []string{
			"ITE",
			"MKT",
			"FSA",
			"PRICE",
			"BRANDMASTER",
			"UPC",
		}
	} else if choice == "Sales Rep import" {
		return []string{
			"SALESREPSECURITY",
			"BRANDMASTER",
			"SRM",
		}
	}

	return nil
}

func commandForIntegration(t setup.Target) string {
	var showBatchesCmd string
	if t.GiveMeEverything() {
		requestedFileExtension := "CATALOGLANG"
		showBatchesCmd = fmt.Sprintf(
			`cd /client/%s/archive; ls *.%s | sed -n 's/\..*//p' | sort | uniq | tail -n 20 | tac`,
			t.Env.SubFolder,
			requestedFileExtension,
		)
	} else {
		showBatchesCmd = fmt.Sprintf(
			`cd /client/%s/archive; ls *.%s | sed -n 's/\..*//p' | sort | uniq | tail -n 20 | tac`,
			t.Env.SubFolder,
			getRequestedFileExtensions(t.Integration)[0],
		)
	}
	return showBatchesCmd
}
