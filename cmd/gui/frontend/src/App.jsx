import {useState} from 'react';
import './App.css';
import {OpenXSPFFile} from "../wailsjs/go/main/App";

function App() {
    const [status, setStatus] = useState("Выберите XSPF плейлист для начала работы");
    const [playlist, setPlaylist] = useState(null);
    const [tracks, setTracks] = useState([]);
    
    // Функция для открытия XSPF файла
    function openXSPFFile() {
        setStatus("Открывается диалог выбора файла...");
        
        OpenXSPFFile()
            .then((result) => {
                if (result) {
                    setPlaylist(result);
                    setTracks(result.Tracks || []);
                    setStatus(`Плейлист "${result.Title}" загружен. Треков: ${result.Tracks ? result.Tracks.length : 0}`);
                } else {
                    setStatus("Выбор файла отменен");
                }
            })
            .catch((err) => {
                console.error(err);
                setStatus(`Ошибка при открытии файла: ${err.message || err}`);
            });
    }

    return (
        <div id="App">
            <div className="header">
                <h1>Playlist Helper</h1>
                <div className="status">{status}</div>
            </div>
            
            <div className="button-container">
                <button className="btn primary-btn" onClick={openXSPFFile}>Открыть XSPF плейлист</button>
            </div>
            
            {playlist && (
                <div className="playlist-info">
                    <h2>{playlist.Title || "Без названия"}</h2>
                    <p>Путь: {playlist.FilePath}</p>
                    <p>Рабочая директория: {playlist.WorkingDir || "Не указана"}</p>
                    
                    <h3>Треки ({tracks.length}):</h3>
                    <div className="tracks-list">
                        {tracks.map((track, index) => (
                            <div key={index} className="track-item">
                                <div className="track-number">{track.TrackNumber || index + 1}</div>
                                <div className="track-info">
                                    <div className="track-title">{track.Title || track.FilePath.split('/').pop()}</div>
                                    {track.Artist && <div className="track-artist">{track.Artist}</div>}
                                    {track.Album && <div className="track-album">{track.Album}</div>}
                                    {track.Date && <div className="track-date">{track.Date}</div>}
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            )}
        </div>
    )
}

export default App
