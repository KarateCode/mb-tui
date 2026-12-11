package wwwinc_setup_integration

import (
	"fmt"
	"os"
	"strings"

	setup "example.com/downloader/scripts/setup_integration"
)

type Model = setup.Model

func NewModel() *Model {
	return setup.NewModel(setup.Config{
		ClientName:         "Wwwinc",
		Envs:               environments(),
		IntegrationTypes:   integrationListItems(),
		RequiredFiles:      getRequestedFileExtensions,
		ListBatchesCmd:     commandForIntegration,
		CopyBatchCmd:       generateCopyFilesCmd,
		CleanupCmd:         generateCleanServerFilesCmd,
		FileMatches:        fileMatches,
		AfterDownload:      touchDoneFile,
		UpdatesLocalClient: true,
		RunHint: func(t setup.Target) string {
			return "job --type=WWWINC_FILE_INTEGRATION_IMPORT"
		},
	})
}

// Files are named <batch>.<EXT>, and some extensions are prefixes of others
// (CAT and CATALOG), so match the whole extension.
func fileMatches(fileName, ext string) bool {
	return strings.HasSuffix(fileName, "."+ext)
}

func touchDoneFile(batch string) error {
	f, err := os.OpenFile(batch+".DON", os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("could not create %s.DON: %w", batch, err)
	}
	return f.Close()
}
