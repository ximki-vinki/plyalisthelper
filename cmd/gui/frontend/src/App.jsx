import {useState, useEffect} from 'react';
import './App.css';
import {OpenXSPFFile, SelectWorkingDirectory, SavePlaylist, GetLogEntries, SetFrontendReady} from "../wailsjs/go/main/App";
import * as runtime from "../wailsjs/runtime/runtime";

function App() {
    const [status, setStatus] = useState("Выберите XSPF плейлист для начала работы");
    const [playlist, setPlaylist] = useState(null);
    const [tracks, setTracks] = useState([]);
    const [loading, setLoading] = useState(false);
    const [logs, setLogs] = useState([]);
    
    // Функция для настройки подписок на события логирования
    function setupEventListeners() {
        // Сначала отписываемся от всех событий, чтобы избежать дублирования
        runtime.EventsOff("log_entry");
        
        // Подписка на новые логи
        runtime.EventsOn("log_entry", (entry) => {
            console.log("Получено событие log_entry:", entry);
            setLogs(prevLogs => [...prevLogs, entry]);
        });
        
        // Сообщаем бэкенду, что фронтенд готов к приему событий
        SetFrontendReady(true).catch(err => {
            console.error("Ошибка при установке флага готовности:", err);
        });
        
        console.log("Подписки на события настроены и флаг готовности установлен");
    }
    
    // Подписываемся на события логирования при загрузке компонента
    useEffect(() => {
        console.log("Компонент App загружен, настраиваем обработчики событий");
        
        // Настраиваем подписки на события
        setupEventListeners();
        
        // Загружаем существующие логи из буфера
        console.log("Запрашиваем логи из буфера");
        GetLogEntries().then(entries => {
            console.log("Получен ответ от GetLogEntries");
            if (entries && entries.length > 0) {
                console.log("Загружено логов из буфера:", entries.length);
                setLogs(entries);
            } else {
                console.log("Буфер логов пуст или не получен");
            }
        }).catch(err => {
            console.error("Ошибка при получении логов:", err);
        });
        
        // Отписываемся при размонтировании
        return () => {
            console.log("Компонент App размонтируется, отписываемся от событий");
            
            // Сообщаем бэкенду, что фронтенд больше не готов к приему событий
            SetFrontendReady(false).catch(err => {
                console.error("Ошибка при сбросе флага готовности:", err);
            });
            
            // Отписываемся от событий
            runtime.EventsOff("log_entry");
            console.log("Успешно отписались от события 'log_entry'");
        };
    }, []);
    
    // Функция для открытия XSPF файла
    function openXSPFFile() {
        // Убедимся, что подписки на события активны перед началом загрузки
        setupEventListeners();
        
        setStatus("Открывается диалог выбора файла...");
        setLoading(true);
        // Очищаем логи перед загрузкой
        setLogs([]);
        
        // Небольшая задержка, чтобы подписки точно успели активироваться
        setTimeout(() => {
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
                })
                .finally(() => {
                    setLoading(false);
                });
        }, 100);
    }
    
    // Функция для выбора рабочей директории
    function selectWorkingDirectory() {
        if (!playlist) {
            setStatus("Сначала необходимо открыть плейлист");
            return;
        }
        
        // Убедимся, что подписки на события активны перед началом операции
        setupEventListeners();
        
        setStatus("Открывается диалог выбора директории...");
        setLoading(true);
        
        // Небольшая задержка, чтобы подписки точно успели активироваться
        setTimeout(() => {
            SelectWorkingDirectory()
                .then((result) => {
                    if (result) {
                        setPlaylist(result);
                        setStatus(`Рабочая директория изменена на: ${result.WorkingDir}`);
                    } else {
                        setStatus("Выбор директории отменен");
                    }
                })
                .catch((err) => {
                    console.error(err);
                    setStatus(`Ошибка при выборе директории: ${err.message || err}`);
                })
                .finally(() => {
                    setLoading(false);
                });
        }, 100);
    }
    
    // Функция для сохранения плейлиста
    function savePlaylist() {
        if (!playlist) {
            setStatus("Сначала необходимо открыть плейлист");
            return;
        }
        
        // Убедимся, что подписки на события активны перед началом операции
        setupEventListeners();
        
        setStatus("Сохранение плейлиста...");
        setLoading(true);
        
        // Небольшая задержка, чтобы подписки точно успели активироваться
        setTimeout(() => {
            SavePlaylist()
                .then(() => {
                    setStatus(`Плейлист "${playlist.Title}" успешно сохранен в ${playlist.FilePath}`);
                })
                .catch((err) => {
                    console.error(err);
                    setStatus(`Ошибка при сохранении плейлиста: ${err.message || err}`);
                })
                .finally(() => {
                    setLoading(false);
                });
        }, 100);
    }

    return (
        <div id="App" className={loading ? 'loading' : ''}>
            <div className="header">
                <h1>Playlist Helper</h1>
                <div className="status">{status}</div>
            </div>
            
            <div className="app-container">
                {/* Левая панель с кнопками */}
                <div className="sidebar">
                    <div className="button-group">
                        <button className="btn primary-btn" onClick={openXSPFFile} disabled={loading}>
                            Открыть XSPF плейлист
                        </button>
                        
                        <button 
                            className={`btn ${!playlist ? 'disabled-btn' : 'secondary-btn'}`} 
                            onClick={selectWorkingDirectory} 
                            disabled={!playlist || loading}
                        >
                            Выбрать рабочую директорию
                        </button>
                        
                        <button 
                            className={`btn ${!playlist ? 'disabled-btn' : 'secondary-btn'}`} 
                            onClick={savePlaylist} 
                            disabled={!playlist || loading}
                        >
                            Сохранить плейлист
                        </button>
                    </div>
                    
                    {playlist && (
                        <div className="playlist-summary">
                            <h3>Информация о плейлисте</h3>
                            <p><strong>Название:</strong> {playlist.Title || "Без названия"}</p>
                            <p><strong>Файл:</strong> {playlist.FilePath}</p>
                            <p><strong>Рабочая директория:</strong> {playlist.WorkingDir || "Не указана"}</p>
                            <p><strong>Количество треков:</strong> {tracks.length}</p>
                        </div>
                    )}
                </div>
                
                {/* Правая панель с информацией о плейлисте */}
                <div className="content">
                    {playlist ? (
                        <div className="playlist-content">
                            <h2>Треки ({tracks.length}):</h2>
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
                    ) : (
                        <div className="no-playlist">
                            <p>Откройте XSPF плейлист, чтобы увидеть его содержимое</p>
                        </div>
                    )}
                </div>
            </div>
            
            {/* Оверлей загрузки - упрощённый вариант из работающей версии */}
            {loading && (
                <div className="loading-overlay">
                    <div className="loading-spinner"></div>
                </div>
            )}
        </div>
    )
}

export default App
