package buildinfo

import "runtime/debug"

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Get renvoie les valeurs injectées par -ldflags. Faute d'injection, le commit et sa date sont
// lus dans les infos VCS que go build ajoute au binaire depuis un dépôt git : un build local
// les a donc sans rien passer. Un build Docker n'a pas .git dans son contexte et doit toujours
// les injecter.
func Get() Info {
	return get(debug.ReadBuildInfo)
}

func get(read func() (*debug.BuildInfo, bool)) Info {
	info := Info{Version: Version, Commit: Commit, Date: Date}
	if Commit != "none" {
		return info
	}
	buildInfo, ok := read()
	if !ok {
		return info
	}
	for _, setting := range buildInfo.Settings {
		switch setting.Key {
		case "vcs.revision":
			info.Commit = setting.Value
		case "vcs.time":
			if Date == "unknown" {
				info.Date = setting.Value
			}
		}
	}
	return info
}
