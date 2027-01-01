package router

import (
	"github.com/dlr0w/Translation_study/backend/internal/handler"
	"github.com/gin-gonic/gin"
)

func New() (*gin.Engine, error) {
	r := gin.Default()

	// 信頼するリバースプロキシを設定していない為nil
	// 将来的に導入する時に修正
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	r.GET("/health", handler.Health)

	return r, nil
}
