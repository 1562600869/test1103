package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 4817, "服务端口")
	flag.Parse()

	db, err := InitDB("dancestudio.db")
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	srv := &Server{DB: db}
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("街舞工作室管理系统启动 → http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
