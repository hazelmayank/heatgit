package msgs

type RepoFoundMsg string
type ScanDoneMsg []string
type RepoStatsMsg struct {
	Repo  string
	Count int
}

type AllStatsDoneMsg struct{}

type ErrMsg error
