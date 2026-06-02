package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Server struct {
	DB *sql.DB
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) writeError(w http.ResponseWriter, status int, msg string) {
	s.writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListStudents(s.DB)
		if err != nil {
			s.writeError(w, 500, err.Error())
			return
		}
		s.writeJSON(w, 200, list)

	case http.MethodPost:
		var stu Student
		if err := json.NewDecoder(r.Body).Decode(&stu); err != nil {
			s.writeError(w, 400, "无效数据")
			return
		}
		id, err := CreateStudent(s.DB, stu)
		if err != nil {
			s.writeError(w, 500, err.Error())
			return
		}
		s.writeJSON(w, 201, map[string]int64{"id": id})

	default:
		s.writeError(w, 405, "方法不允许")
	}
}

func (s *Server) handlePromote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, 405, "方法不允许")
		return
	}
	var req struct {
		StudentID int64  `json:"student_id"`
		NewLevel  string `json:"new_level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, 400, "无效数据")
		return
	}
	if err := PromoteStudent(s.DB, req.StudentID, req.NewLevel); err != nil {
		s.writeError(w, 400, err.Error())
		return
	}
	s.writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) handlePromotions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, 405, "方法不允许")
		return
	}
	list, err := ListPromotions(s.DB)
	if err != nil {
		s.writeError(w, 500, err.Error())
		return
	}
	s.writeJSON(w, 200, list)
}

func (s *Server) handlePerformances(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := ListPerformances(s.DB)
		if err != nil {
			s.writeError(w, 500, err.Error())
			return
		}
		s.writeJSON(w, 200, list)

	case http.MethodPost:
		var p Performance
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			s.writeError(w, 400, "无效数据")
			return
		}
		id, err := CreatePerformance(s.DB, p)
		if err != nil {
			s.writeError(w, 500, err.Error())
			return
		}
		s.writeJSON(w, 201, map[string]int64{"id": id})

	default:
		s.writeError(w, 405, "方法不允许")
	}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, 405, "方法不允许")
		return
	}
	var req struct {
		StudentID     int64 `json:"student_id"`
		PerformanceID int64 `json:"performance_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, 400, "无效数据")
		return
	}
	if err := RegisterPerformance(s.DB, req.StudentID, req.PerformanceID); err != nil {
		s.writeError(w, 400, err.Error())
		return
	}
	s.writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) handleRegistrations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, 405, "方法不允许")
		return
	}
	q := r.URL.Query()
	pidStr := q.Get("performance_id")
	if pidStr == "" {
		s.writeError(w, 400, "缺少 performance_id")
		return
	}
	pid, err := strconv.ParseInt(pidStr, 10, 64)
	if err != nil {
		s.writeError(w, 400, "无效 performance_id")
		return
	}
	list, err := ListRegistrations(s.DB, pid)
	if err != nil {
		s.writeError(w, 500, err.Error())
		return
	}
	s.writeJSON(w, 200, list)
}

func (s *Server) handlePay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, 405, "方法不允许")
		return
	}
	var req struct {
		StudentID     int64 `json:"student_id"`
		PerformanceID int64 `json:"performance_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, 400, "无效数据")
		return
	}
	if err := MarkPaid(s.DB, req.StudentID, req.PerformanceID); err != nil {
		s.writeError(w, 400, err.Error())
		return
	}
	s.writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, 405, "方法不允许")
		return
	}
	ms, err := GetMonthlyStats(s.DB)
	if err != nil {
		s.writeError(w, 500, err.Error())
		return
	}
	sd, err := GetStyleDistribution(s.DB)
	if err != nil {
		s.writeError(w, 500, err.Error())
		return
	}
	s.writeJSON(w, 200, map[string]interface{}{
		"monthly":     ms,
		"style_dist":  sd,
	})
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/students", s.handleStudents)
	mux.HandleFunc("/api/promote", s.handlePromote)
	mux.HandleFunc("/api/promotions", s.handlePromotions)
	mux.HandleFunc("/api/performances", s.handlePerformances)
	mux.HandleFunc("/api/register", s.handleRegister)
	mux.HandleFunc("/api/registrations", s.handleRegistrations)
	mux.HandleFunc("/api/pay", s.handlePay)
	mux.HandleFunc("/api/stats", s.handleStats)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "static/index.html")
			return
		}
		http.FileServer(http.Dir("static")).ServeHTTP(w, r)
	})
	fmt.Println("API routes registered")
}
