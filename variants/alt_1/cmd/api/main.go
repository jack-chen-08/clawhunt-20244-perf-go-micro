// 命令 api：rulechk 风控规则批量命中服务的入口。
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"rulechk/internal/httpapi"
	"rulechk/internal/ruleset"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	flag.Parse()

	st := ruleset.New()
	srv := httpapi.NewServer(st)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("rulechk listening addr=%s rules=%d", *addr, len(st.Rules()))
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
