package models

// Playlist represents information about a playlist, including its title,
// list of tracks, the playlist file path, and the working directory for files.
//
// Fields:
//   - Title: The title of the playlist.
//   - Tracks: A list of tracks (currently an interface slice, each element should be a Track type).
//   - FilePath: The path to the playlist file.
//   - TracksDir: Array of directories containing track files.
//   - WorkingDir: The working directory for files.
type Playlist struct {
	Title      string
	Tracks     []interface{} // TODO реализовать модель Track
	FilePath   string
	TracksDir  []string // Массив директорий с файлами треков
	WorkingDir string   // Пока пустая
}
