package models

// Playlist represents information about a playlist, including its title,
// list of tracks, the playlist file path, and the working directory for files.
//
// Fields:
//   - Title: The title of the playlist.
//   - Tracks: A list of tracks (currently an interface slice, each element should be a Track type).
//   - FilePath: The path to the playlist file.
//   - WorkingDir: The working directory for files.
type Playlist struct {
	Title      string
	Tracks     []interface{} // TODO реализовать модель Track
	TracksDir  []string      //TODO временно вместо Track
	FilePath   string
	WorkingDir string
}
