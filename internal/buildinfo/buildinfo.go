package buildinfo

const appName = "go-im"

var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"builtAt"`
}

func Current() Info {
	return Info{
		Name:    appName,
		Version: Version,
		Commit:  Commit,
		BuiltAt: BuildDate,
	}
}
