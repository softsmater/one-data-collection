package api

// MusicInfo 音乐信息结构
type MusicInfo struct {
	SongName    string   `json:"song_name"`
	Artist      string   `json:"artist"`
	Album       string   `json:"album"`
	Duration    int      `json:"duration"`
	ReleaseDate string   `json:"release_date"`
	Genres      []string `json:"genres"`
	Lyrics      string   `json:"lyrics"`
	CoverURL    string   `json:"cover_url"`
}

// ApiResponse 第三方API响应结构
type ApiResponse struct {
	Success bool      `json:"success"`
	Data    MusicInfo `json:"data"`
	Error   *string   `json:"error,omitempty"`
}

// MusicRequest 音乐请求参数
type MusicRequest struct {
	SongName string `json:"song_name" form:"songName"`
}