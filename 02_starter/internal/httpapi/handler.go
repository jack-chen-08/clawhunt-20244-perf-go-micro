// Package httpapi 提供 rulechk 的 HTTP 入口（批量风控规则命中）。
package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"rulechk/internal/ruleset"
)

// 请求体上限与单次事件条数上限（题面要求，初版未落地：见 FIX_LOG.md P3/P4）。
const (
	MaxBodyBytes = 1 << 20
	MaxItems     = 2000
)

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

// Server 把 Store 挂到 HTTP 上。
type Server struct {
	st *ruleset.Store
}

// NewServer 用给定的 Store 构造 HTTP 服务。
func NewServer(st *ruleset.Store) *Server {
	return &Server{st: st}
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

// handleEvaluate 是批量判定的主路径。
func (s *Server) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errBody("METHOD_NOT_ALLOWED"))
		return
	}

	// BUG(P3): 不设请求体上限，超过 1 MiB 的请求体照单全收（应 413 PAYLOAD_TOO_LARGE）。
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		s.st.CountRejected()
		writeJSON(w, http.StatusBadRequest, errBody("BAD_JSON"))
		return
	}

	var req evaluateRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		s.st.CountRejected()
		s.st.CountRequest(0)
		// BUG(P6): 把解码器内部错误原文回显给调用方（应只回 {"error":"BAD_JSON"}）。
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error":  "BAD_JSON",
			"detail": err.Error(),
		})
		return
	}

	if len(req.Items) == 0 {
		s.st.CountRejected()
		s.st.CountRequest(0)
		writeJSON(w, http.StatusBadRequest, errBody("EMPTY_BATCH"))
		return
	}
	// BUG(P4): 不检查 len(req.Items) > MaxItems（应 413 TOO_MANY_ITEMS）。
	// BUG(P5): 不校验 id / channel / amount / tags（应 400 + 各自错误码）。

	s.st.CountRequest(len(req.Items))

	out := make([]Result, 0, len(req.Items))
	for _, it := range req.Items {
		out = append(out, s.matchItem(it))
	}
	writeJSON(w, http.StatusOK, evaluateResponse{Results: out, Count: len(out)})
}

// matchItem 逐条规则做匹配，返回优先级最高的命中规则。
func (s *Server) matchItem(it Item) Result {
	best := Result{ID: it.ID, Rule: "", Decision: "allow", Priority: 0}
	for _, rule := range s.st.Rules() {
		// BUG(P2): 每条事件都从表头扫到表尾，先按 channel 建索引就不必如此。
		s.st.CountEval()
		if rule.Channel != "" && rule.Channel != it.Channel {
			continue
		}
		if it.Amount < rule.MinAmount {
			continue
		}
		if rule.MaxAmount != 0 && it.Amount > rule.MaxAmount {
			continue
		}
		if rule.TagPrefix != "" && !hasPrefixTag(it.Tags, rule.TagPrefix) {
			continue
		}
		if rule.Pattern != "" {
			// BUG(P1): 每条事件 × 每条规则都重新编译同一个正则（应每个模式只编一次）。
			re, err := s.st.Compile(rule.Pattern)
			if err != nil || !re.MatchString(it.ID) {
				continue
			}
		}
		if best.Rule == "" || rule.Priority > best.Priority ||
			(rule.Priority == best.Priority && rule.ID < best.Rule) {
			best = Result{ID: it.ID, Rule: rule.ID, Decision: rule.Decision, Priority: rule.Priority}
		}
	}
	return best
}

func hasPrefixTag(tags []string, prefix string) bool {
	for _, t := range tags {
		if strings.HasPrefix(t, prefix) {
			return true
		}
	}
	return false
}
