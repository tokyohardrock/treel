package shared

type Sort int

const (
	None Sort = iota
	Alphabetically
	ModTime
)

type EntryMeadata struct {
	Name           string
	IsDir          bool
	Path           string
	Level          int
	IsClosingEntry bool
}
