// Package httpapi 提供 rulechk 的 HTTP 入口（批量风控规则命中）。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"rulechk/internal/ruleset"
)

// 请求体上限与单次事件条数上限。
const (
	MaxBodyBytes = 1 << 20
	MaxItems     = 2000
	MaxAmount    = 100000000
	MaxTags      = 5
)

// idRe 是事件 id 的合法形状：I- 加 1 到 5 位数字。
var idRe = regexp.MustCompile(`^I-\d{1,5}$`)

// Item 是一笔待判事件。
type Item struct {
	ID      string   `json:"id"`
	Amount  int      `json:"amount"`
	Channel string   `json:"channel"`
	Tags    []string `json:"tags"`
}

// Result 是一笔事件的判定结果。无规则命中时 Rule=="" 且 Decision=="allow" 且 Priority==0。
type Result struct {
	ID       string `json:"id"`
	Rule     string `json:"rule"`
	Decision string `json:"decision"`
	Priority int    `json:"priority"`
}

type evaluateRequest struct {
	Items []Item `json:"items"`
}

type evaluateResponse struct {
	Results []Result `json:"results"`
	Count   int      `json:"count"`
}

// Server 把 Store 与匹配引擎挂到 HTTP 上。
type Server struct {
	st  *ruleset.Store
	eng *ruleset.Engine
}

// NewServer 用给定的 Store 构造 HTTP 服务（引擎在构造期预编译模式、建好渠道索引）。
func NewServer(st *ruleset.Store) *Server {
	return &Server{st: st, eng: ruleset.NewEngine(st)}
}

// Handler 返回路由表：
//
//	POST /v1/evaluate  批量判定
//	GET  /v1/stats     计数器
//	GET  /v1/healthz   存活探针
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/evaluate", s.handleEvaluate)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/healthz", s.handleHealth)
	mux.HandleFunc("/", s.handleNotFound)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func errBody(code string) map[string]string {
	return map[string]string{"error": code}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errBody("METHOD_NOT_ALLOWED"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, errBody("NOT_FOUND"))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errBody("METHOD_NOT_ALLOWED"))
		return
	}
	writeJSON(w, http.StatusOK, s.st.Stats())
}

func (s *Server) reject(w http.ResponseWriter, status int, code string, items int) {
	s.st.CountRejected()
	s.st.CountRequest(items)
	writeJSON(w, status, errBody(code))
}

// handleEvaluate 是批量判定的主路径。
func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errBody("METHOD_NOT_ALLOWED"))
		return
	}

	// ① 请求体上限：用 MaxBytesReader 卡住读取，超限后解码报 MaxBytesError。
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	var req evaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			s.reject(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", 0)
			return
		}
		s.reject(w, http.StatusBadRequest, "BAD_JSON", 0)
		return
	}

	if len(req.Items) == 0 {
		s.reject(w, http.StatusBadRequest, "EMPTY_BATCH", 0)
		return
	}
	if len(req.Items) > MaxItems {
		s.reject(w, http.StatusRequestEntityTooLarge, "TOO_MANY_ITEMS", 0)
		return
	}

	// ② 字段校验：先校验整批，再进热路径，保证批内任一非法则整批拒。
	for _, it := range req.Items {
		if !idRe.MatchString(it.ID) {
			s.reject(w, http.StatusBadRequest, "BAD_ITEM_ID", 0)
			return
		}
		if !channelAllowed(it.Channel) {
			s.reject(w, http.StatusBadRequest, "BAD_CHANNEL", 0)
			return
		}
		if it.Amount <= 0 || it.Amount > MaxAmount {
			s.reject(w, http.StatusBadRequest, "BAD_AMOUNT", 0)
			return
		}
		if len(it.Tags) > MaxTags {
			s.reject(w, http.StatusBadRequest, "BAD_TAGS", 0)
			return
		}
	}

	s.st.CountRequest(len(req.Items))

	out := make([]Result, 0, len(req.Items))
	for _, it := range req.Items {
		rule, ok := s.eng.Evaluate(it.ID, it.Amount, it.Channel, it.Tags)
		if !ok {
			out = append(out, Result{ID: it.ID, Rule: "", Decision: "allow", Priority: 0})
			continue
		}
		out = append(out, Result{
			ID:       it.ID,
			Rule:     rule.ID,
			Decision: rule.Decision,
			Priority: rule.Priority,
		})
	}
	writeJSON(w, http.StatusOK, evaluateResponse{Results: out, Count: len(out)})
}

func channelAllowed(ch string) bool {
	for _, c := range ruleset.Channels {
		if c == ch {
			return true
		}
	}
	return false
}
