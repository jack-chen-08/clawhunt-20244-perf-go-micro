// Package httpapi 提供 rulechk 的 HTTP 入口（另一套实现：LimitReader 读体 + 手写校验）。
package httpapi

import (
	"encoding/json"
	"io"
	"net/http"

	"rulechk/internal/ruleset"
)

const (
	MaxBodyBytes = 1 << 20
	MaxItems     = 2000
	MaxAmount    = 100000000
	MaxTags      = 5
)

// Item 是一笔待判事件。
type Item struct {
	ID      string   `json:"id"`
	Amount  int      `json:"amount"`
	Channel string   `json:"channel"`
	Tags    []string `json:"tags"`
}

// Result 是一笔事件的判定结果。无命中时 Rule 为空串、Decision 为 allow、Priority 为 0。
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

// Server 把 Store 与匹配计划挂到 HTTP 上。
type Server struct {
	st   *ruleset.Store
	plan *ruleset.Plan
}

// NewServer 用给定 Store 构造服务，索引在构造期一次建好。
func NewServer(st *ruleset.Store) *Server {
	return &Server{st: st, plan: ruleset.BuildPlan(st)}
}

// Handler 返回路由表：POST /v1/evaluate、GET /v1/stats、GET /v1/healthz。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/evaluate", s.evaluate)
	mux.HandleFunc("/v1/stats", s.stats)
	mux.HandleFunc("/v1/healthz", s.health)
	mux.HandleFunc("/", s.notFound)
	return mux
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	fail(w, http.StatusNotFound, "NOT_FOUND")
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}
	reply(w, http.StatusOK, s.st.Stats())
}

func (s *Server) deny(w http.ResponseWriter, status int, code string) {
	s.st.CountRejected()
	s.st.CountRequest(0)
	fail(w, status, code)
}

// idShape 手写校验：前缀 I- 加 1 至 5 位十进制数字。
func idShape(s string) bool {
	if len(s) < 3 || len(s) > 7 || s[0] != 'I' || s[1] != '-' {
		return false
	}
	for i := 2; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func channelOK(ch string) bool {
	switch ch {
	case "wallet", "card", "bank", "cash", "crypto":
		return true
	}
	return false
}

func (s *Server) evaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}

	// 读体时多读 1 字节：读到的长度超过上限即判超限，不需要 MaxBytesReader。
	raw, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes+1))
	if err != nil {
		s.deny(w, http.StatusBadRequest, "BAD_JSON")
		return
	}
	if len(raw) > MaxBodyBytes {
		s.deny(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
		return
	}

	var req evaluateRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		s.deny(w, http.StatusBadRequest, "BAD_JSON")
		return
	}
	if len(req.Items) == 0 {
		s.deny(w, http.StatusBadRequest, "EMPTY_BATCH")
		return
	}
	if len(req.Items) > MaxItems {
		s.deny(w, http.StatusRequestEntityTooLarge, "TOO_MANY_ITEMS")
		return
	}
	for _, it := range req.Items {
		switch {
		case !idShape(it.ID):
			s.deny(w, http.StatusBadRequest, "BAD_ITEM_ID")
			return
		case !channelOK(it.Channel):
			s.deny(w, http.StatusBadRequest, "BAD_CHANNEL")
			return
		case it.Amount <= 0 || it.Amount > MaxAmount:
			s.deny(w, http.StatusBadRequest, "BAD_AMOUNT")
			return
		case len(it.Tags) > MaxTags:
			s.deny(w, http.StatusBadRequest, "BAD_TAGS")
			return
		}
	}

	s.st.CountRequest(len(req.Items))
	out := make([]Result, len(req.Items))
	for i, it := range req.Items {
		rule, ok := s.plan.Evaluate(it.ID, it.Amount, it.Channel, it.Tags)
		if !ok {
			out[i] = Result{ID: it.ID, Decision: "allow"}
			continue
		}
		out[i] = Result{ID: it.ID, Rule: rule.ID, Decision: rule.Decision, Priority: rule.Priority}
	}
	reply(w, http.StatusOK, evaluateResponse{Results: out, Count: len(out)})
}
