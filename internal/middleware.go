package internal

import (
	"log"
	"net/http"
	"time"
)

// Logger 日志中间件
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 记录请求信息
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)

		// 调用下一个处理器
		next.ServeHTTP(w, r)

		// 记录请求完成时间
		log.Printf("%s %s %s took %v", r.RemoteAddr, r.Method, r.URL.Path, time.Since(start))
	})
}

// Recovery 恢复中间件，处理panic
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal Server Error"))
			}
		}()

		// 调用下一个处理器
		next.ServeHTTP(w, r)
	})
}