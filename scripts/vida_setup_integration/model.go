package vida_setup_integration

import (
	"strings"

	setup "example.com/downloader/scripts/setup_integration"
)

type Model = setup.Model

func NewModel() *Model {
	return setup.NewModel(setup.Config{
		ClientName:       "Vida",
		Envs:             environments(),
		Regions:          regions(),
		IntegrationTypes: integrationListItems(),
		RequiredFiles:    getRequestedFileExtensions,
		ListBatchesCmd:   commandForIntegration,
		CopyBatchCmd:     generateCopyFilesCmd,
		CleanupCmd:       generateCleanServerFilesCmd,
		FileMatches:      fileMatches,
		AlwaysDownload:   isDoneFile,
		// The region's client code (vidagroup-us or vidagroup-ca) picks the record.
		UpdatesLocalClient: true,
		RunHint: func(t setup.Target) string {
			return "job --type=VIDA_FILE_INTEGRATION_IMPORT"
		},
	})
}

// Match the whole feed name so envoyaccnt doesn't also pick up envoyaccnt-sls.
func fileMatches(fileName, ext string) bool {
	return strings.HasSuffix(fileName, "_"+ext+".csv")
}

// The integration only processes batches that have a DONE marker.
func isDoneFile(fileName string) bool {
	return strings.HasSuffix(fileName, "_DONE")
}
