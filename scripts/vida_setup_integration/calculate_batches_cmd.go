package vida_setup_integration

import (
	"fmt"

	setup "example.com/downloader/scripts/setup_integration"
)

func getRequestedFileExtensions(choice string) []string {
	if choice == "Product Import" {
		return []string{"envoyitems", "envoycolor"}
	} else if choice == "Customer Import" {
		return []string{"envoyaccnt"}
	} else if choice == "Customer-SalesRep Mapping Import" {
		return []string{"envoyaccnt-sls"}
	} else if choice == "ATP/Inventory Import" {
		return []string{"envoyavail"}
	} else if choice == "Sales Rep Import" {
		return []string{"envoyslsrep"}
	} else if choice == "Invoice Import" {
		return []string{"envoyinvsum"}
	} else if choice == "Historical Orders Import" {
		return []string{"envoyreport", "envoyreportdet"}
	} else if choice == "Order Confirmation Import" {
		return []string{"envoyconfirm"}
	}

	return nil
}

func archiveDir(t setup.Target) string {
	return fmt.Sprintf("/client/%s/ftp/%s/archive", t.Env.SubFolder, t.Region.Folder)
}

// Batch files are named <datestamp>_envoy<feed>.csv, plus a <datestamp>_DONE marker.
func commandForIntegration(t setup.Target) string {
	if t.GiveMeEverything() {
		return fmt.Sprintf(
			`cd %s; ls *_envoy*.csv 2>/dev/null | sed -n 's/_envoy.*\.csv//p' | sort | uniq | tail -n 100 | tac`,
			archiveDir(t),
		)
	}

	return fmt.Sprintf(
		`cd %s; ls *_%s.csv 2>/dev/null | sed -n 's/_envoy.*\.csv//p' | sort | uniq | tail -n 20 | tac`,
		archiveDir(t),
		getRequestedFileExtensions(t.Integration)[0],
	)
}
