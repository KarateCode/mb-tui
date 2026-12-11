package setup_integration

import "strings"

const AllIntegrations = "Nope! Give me them all"

type Env struct {
	Name       string
	SshServer  string
	SubFolder  string
	ClientCode string
}

type Region struct {
	Name       string
	Folder     string
	ClientCode string
}

// Target is everything the user has picked so far, handed to the client
// specific command builders.
type Target struct {
	Env         Env
	Region      Region
	Integration string
}

func (t Target) ClientCode() string {
	if t.Region.ClientCode != "" {
		return t.Region.ClientCode
	}
	return t.Env.ClientCode
}

func (t Target) GiveMeEverything() bool {
	return t.Integration == AllIntegrations
}

type Config struct {
	// Short client name, e.g. "Peak", used in menu titles and the checklist.
	ClientName string
	Envs       []Env
	// Optional. When empty the region menu is skipped.
	Regions []Region
	// Integration choices, not including AllIntegrations, which is always offered first.
	IntegrationTypes []string

	RequiredFiles  func(integration string) []string
	ListBatchesCmd func(t Target) string
	CopyBatchCmd   func(t Target, batch, dumpDir string) string
	CleanupCmd     func(t Target, batch, dumpDir string) string

	// Reports whether a file belongs to one required file type. Defaults to
	// a substring match.
	FileMatches func(fileName, requiredFile string) bool
	// Optional. Files that are downloaded even when trimming to an integration.
	AlwaysDownload func(fileName string) bool
	// Optional. Runs locally once every file is downloaded.
	AfterDownload func(batch string) error
	// Optional. A sample command for running the integration locally.
	RunHint func(t Target) string
	// Offer to point the local Client record at the download folder.
	// Requires $DATABASE_NAME.
	UpdatesLocalClient bool
}

func (c Config) fileMatches(fileName, requiredFile string) bool {
	if c.FileMatches != nil {
		return c.FileMatches(fileName, requiredFile)
	}
	return strings.Contains(fileName, requiredFile)
}

func (c Config) integrationMenuItems() []string {
	return append([]string{AllIntegrations}, c.IntegrationTypes...)
}

func (c Config) findEnv(name string) Env {
	for _, env := range c.Envs {
		if env.Name == name {
			return env
		}
	}
	return Env{}
}

func (c Config) findRegion(name string) Region {
	for _, region := range c.Regions {
		if region.Name == name {
			return region
		}
	}
	return Region{}
}

// filesToDownload trims the copied batch down to the chosen integration.
func (c Config) filesToDownload(t Target, allFiles []string) []string {
	if t.GiveMeEverything() {
		return allFiles
	}

	required := c.RequiredFiles(t.Integration)
	var fileNames []string
	for _, file := range allFiles {
		if c.AlwaysDownload != nil && c.AlwaysDownload(file) {
			fileNames = append(fileNames, file)
			continue
		}
		for _, req := range required {
			if c.fileMatches(file, req) {
				fileNames = append(fileNames, file)
				break
			}
		}
	}
	return fileNames
}

// missingFiles lists the required file types that have no file in the batch.
func (c Config) missingFiles(t Target, allFiles []string) []string {
	if t.GiveMeEverything() {
		return nil
	}

	var missing []string
	for _, req := range c.RequiredFiles(t.Integration) {
		found := false
		for _, file := range allFiles {
			if c.fileMatches(file, req) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, req)
		}
	}
	return missing
}
