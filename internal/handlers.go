package internal

import (
	"encoding/json"
	"net/http"

	"music-api-service/api"
)

// Handler 定义处理器接口
type Handler interface {
	MusicInfo(w http.ResponseWriter, r *http.Request)
}

// handlerImpl 处理器实现
 type handlerImpl struct {
	musicService MusicService
}

// NewHandler 创建处理器实例
func NewHandler(musicService MusicService) Handler {
	return &handlerImpl{
		musicService: musicService,
	}
}

// MusicInfo 处理音乐信息请求
func (h *handlerImpl) MusicInfo(w http.ResponseWriter, r *http.Request) {
	// 只允许GET请求
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(api.ApiResponse{
			Success: false,
			Error:  strPtr("Method not allowed"),
		})
		return
	}

	// 获取歌曲名字参数
	songName := r.URL.Query().Get("songName")
	if songName == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(api.ApiResponse{
			Success: false,
			Error:  strPtr("Missing songName parameter"),
		})
		return
	}

	// 调用音乐服务获取信息
	musicInfo, err := h.musicService.GetMusicInfo(songName)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(api.ApiResponse{
			Success: false,
			Error:  strPtr("Failed to fetch music info: " + err.Error()),
		})
		return
	}

	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 返回JSON响应
	json.NewEncoder(w).Encode(api.ApiResponse{
		Success: true,
		Data:    *musicInfo,
	})
}

// strPtr 辅助函数，将字符串转换为指针
func strPtr(s string) *string {
	return &s
}