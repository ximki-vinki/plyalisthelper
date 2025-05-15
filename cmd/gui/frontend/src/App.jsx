import {useState} from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import {Greet, OpenXSPFFile, GetCurrentPlaylist} from "../wailsjs/go/main/App";

function App() {
    const [resultText, setResultText] = useState("Нажмите на кнопку, чтобы открыть XSPF плейлист");
    const [name, setName] = useState('');
    const [playlist, setPlaylist] = useState(null);
    const [tracks, setTracks] = useState([]);
    
    const updateName = (e) => setName(e.target.value);
    const updateResultText = (result) => setResultText(result);

    function greet() {
        Greet(name).then(updateResultText);
    }
    
    // Функция для открытия XSPF файла
    function openXSPFFile() {
        setResultText("Открывается диалог выбора файла...");
        
        OpenXSPFFile()
            .then((result) => {
                if (result) {
                    setPlaylist(result);
                    setTracks(result.Tracks || []);
                    setResultText(`Плейлист "${result.Title}" успешно загружен. Треков: ${result.Tracks ? result.Tracks.length : 0}`);
                } else {
                    setResultText("Выбор файла отменен");
                }
            })
            .catch((err) => {
                console.error(err);
                setResultText(`Ошибка при открытии файла: ${err.message || err}`);
            });
    }

    return (
        <div id="App">
            <img src={logo} id="logo" alt="logo"/>
            <div id="result" className="result">{resultText}</div>
            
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
            
            <div id="input" className="input-box" style={{marginTop: '20px'}}>
                <input id="name" className="input" onChange={updateName} autoComplete="off" name="input" type="text" placeholder="Введите имя"/>
                <button className="btn" onClick={greet}>Привет</button>
            </div>
        </div>
    )
}

export default App
