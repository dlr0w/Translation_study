package router_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dlr0w/Translation_study/backend/internal/router"
)

func TestHealth(t *testing.T) {
	// ルーターを初期化
	r, err := router.New()
	if err != nil {
		t.Fatalf("ルーターの初期化に失敗: %v", err)
	}

	// リクエストとレスポンス記録用オブジェクトを作成
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()

	// リクエストを実行
	r.ServeHTTP(res, req)

	// ステータスコードを検証
	if res.Code != http.StatusOK {
		t.Fatalf("期待するステータスコードは200, 実査は%d", res.Code)
	}

	// content-Typeを検証
	contentType, _, err := mime.ParseMediaType(
		res.Header().Get("Content-Type"),
	)
	// パースがエラーかつコンテンツタイプがjson以外だった場合
	if err != nil || contentType != "application/json" {
		t.Fatalf("unexpected Content-Type: %s",
			res.Header().Get("Content-Type"))
	}

	// JSON をでコード
	var body struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSONの解析に失敗: %v", err)
	}

	// レスポンスの内容を;検証
	if body.Status != "ok" {
		t.Errorf("期待するStatusはok, 実際は%s", body.Status)
	}

}
