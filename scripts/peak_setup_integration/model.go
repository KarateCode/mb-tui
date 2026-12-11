package peak_setup_integration

import (
	setup "example.com/downloader/scripts/setup_integration"
)

type Model = setup.Model

func NewModel() *Model {
	return setup.NewModel(setup.Config{
		ClientName:       "Peak",
		Envs:             environments(),
		IntegrationTypes: integrationListItems(),
		RequiredFiles:    getRequestedFileExtensions,
		ListBatchesCmd:   commandForIntegration,
		CopyBatchCmd:     generateCopyFilesCmd,
		CleanupCmd:       generateCleanServerFilesCmd,
		RunHint:          runHint,
	})
}

func calcPrefix(clientCode string) string {
	switch clientCode {
	case "cascade-na":
		return "lax_"
	case "bauer-na":
		return "hockey_na_"
	case "bauer-eu":
		return "hockey_eu_"
	default:
		return "hockey_eu_"
	}
}

// Job types come from server/client-modules/peak/lib/integration-stages.ts.
func runHint(t setup.Target) string {
	jobTypes := map[string]string{
		"Product Import":         "PEAK_PRODUCT_IMPORT",
		"Customer Import":        "PEAK_CUSTOMER_IMPORT",
		"Inventory Import":       "PEAK_ATS_IMPORT",
		"SalesRep Import":        "PEAK_SALES_REP_IMPORT",
		"BG/BHC import":          "PEAK_SEGMENT_MAPPING_IMPORT",
		"SalesOrg/PoType Import": "PEAK_SALES_ORG_PO_TYPE_IMPORT",
	}

	jobType, ok := jobTypes[t.Integration]
	if !ok {
		return ""
	}
	return "job --type=" + jobType
}
