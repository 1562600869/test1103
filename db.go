package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var levelOrder = map[string]int{
	"入门": 1,
	"初级": 2,
	"中级": 3,
	"高级": 4,
}

var validDanceTypes = map[string]bool{
	"Breaking": true,
	"Popping":  true,
	"Locking":  true,
	"Hip-hop":  true,
	"Jazz":     true,
	"其他":     true,
}

type Student struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	Phone     string `json:"phone"`
	DanceType string `json:"dance_type"`
	Level     string `json:"level"`
	CreatedAt string `json:"created_at"`
}

type Promotion struct {
	ID         int64  `json:"id"`
	StudentID  int64  `json:"student_id"`
	Nickname   string `json:"nickname"`
	OldLevel   string `json:"old_level"`
	NewLevel   string `json:"new_level"`
	PromotedAt string `json:"promoted_at"`
}

type Performance struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Date          string `json:"date"`
	MaxParticipants int  `json:"max_participants"`
	RegCount      int    `json:"reg_count"`
}

type Registration struct {
	ID            int64  `json:"id"`
	StudentID     int64  `json:"student_id"`
	PerformanceID int64  `json:"performance_id"`
	Nickname      string `json:"nickname"`
	Perfname      string `json:"perfname"`
	Paid          bool   `json:"paid"`
	RegisteredAt  string `json:"registered_at"`
}

type StyleDist struct {
	DanceType string `json:"dance_type"`
	Count     int    `json:"count"`
}

type MonthlyStat struct {
	PerformanceCount int `json:"performance_count"`
	TotalParticipants int `json:"total_participants"`
}

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		phone TEXT NOT NULL,
		dance_type TEXT NOT NULL,
		level TEXT NOT NULL DEFAULT '入门',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS promotions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		old_level TEXT NOT NULL,
		new_level TEXT NOT NULL,
		promoted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(student_id) REFERENCES students(id)
	);
	CREATE TABLE IF NOT EXISTS performances (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		date TEXT NOT NULL,
		max_participants INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		performance_id INTEGER NOT NULL,
		paid INTEGER NOT NULL DEFAULT 0,
		registered_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(student_id, performance_id),
		FOREIGN KEY(student_id) REFERENCES students(id),
		FOREIGN KEY(performance_id) REFERENCES performances(id)
	);
	`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return db, nil
}

func CreateStudent(db *sql.DB, s Student) (int64, error) {
	if _, ok := validDanceTypes[s.DanceType]; !ok {
		return 0, fmt.Errorf("无效舞种: %s", s.DanceType)
	}
	if _, ok := levelOrder[s.Level]; !ok {
		return 0, fmt.Errorf("无效等级: %s", s.Level)
	}
	if s.Nickname == "" || s.Phone == "" {
		return 0, fmt.Errorf("昵称和手机不能为空")
	}
	res, err := db.Exec("INSERT INTO students(nickname, phone, dance_type, level) VALUES(?,?,?,?)",
		s.Nickname, s.Phone, s.DanceType, s.Level)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListStudents(db *sql.DB) ([]Student, error) {
	rows, err := db.Query("SELECT id, nickname, phone, dance_type, level, created_at FROM students ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Nickname, &s.Phone, &s.DanceType, &s.Level, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

func GetStudent(db *sql.DB, id int64) (*Student, error) {
	var s Student
	err := db.QueryRow("SELECT id, nickname, phone, dance_type, level, created_at FROM students WHERE id=?", id).
		Scan(&s.ID, &s.Nickname, &s.Phone, &s.DanceType, &s.Level, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func PromoteStudent(db *sql.DB, studentID int64, newLevel string) error {
	s, err := GetStudent(db, studentID)
	if err != nil {
		return fmt.Errorf("学员不存在")
	}
	oldRank, ok1 := levelOrder[s.Level]
	newRank, ok2 := levelOrder[newLevel]
	if !ok1 || !ok2 {
		return fmt.Errorf("无效等级")
	}
	if newRank != oldRank+1 {
		return fmt.Errorf("必须按顺序晋升: 入门→初级→中级→高级，每次只能升一级")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO promotions(student_id, old_level, new_level) VALUES(?,?,?)", studentID, s.Level, newLevel)
	if err != nil {
		tx.Rollback()
		return err
	}
	_, err = tx.Exec("UPDATE students SET level=? WHERE id=?", newLevel, studentID)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func ListPromotions(db *sql.DB) ([]Promotion, error) {
	rows, err := db.Query(`
		SELECT p.id, p.student_id, s.nickname, p.old_level, p.new_level, p.promoted_at
		FROM promotions p JOIN students s ON p.student_id=s.id
		ORDER BY p.promoted_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Promotion
	for rows.Next() {
		var p Promotion
		if err := rows.Scan(&p.ID, &p.StudentID, &p.Nickname, &p.OldLevel, &p.NewLevel, &p.PromotedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func CreatePerformance(db *sql.DB, p Performance) (int64, error) {
	res, err := db.Exec("INSERT INTO performances(name, date, max_participants) VALUES(?,?,?)",
		p.Name, p.Date, p.MaxParticipants)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListPerformances(db *sql.DB) ([]Performance, error) {
	rows, err := db.Query(`
		SELECT p.id, p.name, p.date, p.max_participants,
			(SELECT COUNT(*) FROM registrations r WHERE r.performance_id=p.id) as reg_count
		FROM performances p ORDER BY p.date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Performance
	for rows.Next() {
		var p Performance
		if err := rows.Scan(&p.ID, &p.Name, &p.Date, &p.MaxParticipants, &p.RegCount); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func RegisterPerformance(db *sql.DB, studentID, performanceID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRow("SELECT 1 FROM registrations WHERE student_id=? AND performance_id=?", studentID, performanceID).Scan(&exists)
	if err == nil {
		return fmt.Errorf("该学员已报名此展演")
	}

	var maxP, curCount int
	err = tx.QueryRow("SELECT max_participants FROM performances WHERE id=?", performanceID).Scan(&maxP)
	if err != nil {
		return fmt.Errorf("展演不存在")
	}
	err = tx.QueryRow("SELECT COUNT(*) FROM registrations WHERE performance_id=?", performanceID).Scan(&curCount)
	if err != nil {
		return err
	}
	if curCount >= maxP {
		return fmt.Errorf("展演人数已满")
	}

	_, err = tx.Exec("INSERT INTO registrations(student_id, performance_id) VALUES(?,?)", studentID, performanceID)
	if err != nil {
		return fmt.Errorf("该学员已报名此展演")
	}
	return tx.Commit()
}

func ListRegistrations(db *sql.DB, performanceID int64) ([]Registration, error) {
	rows, err := db.Query(`
		SELECT r.id, r.student_id, r.performance_id, s.nickname, p.name,
			CASE WHEN r.paid=1 THEN 'true' ELSE 'false' END, r.registered_at
		FROM registrations r
		JOIN students s ON r.student_id=s.id
		JOIN performances p ON r.performance_id=p.id
		WHERE r.performance_id=?
		ORDER BY r.registered_at DESC`, performanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Registration
	for rows.Next() {
		var r Registration
		var paidStr string
		if err := rows.Scan(&r.ID, &r.StudentID, &r.PerformanceID, &r.Nickname, &r.Perfname, &paidStr, &r.RegisteredAt); err != nil {
			return nil, err
		}
		r.Paid = paidStr == "true"
		list = append(list, r)
	}
	return list, nil
}

func MarkPaid(db *sql.DB, studentID, performanceID int64) error {
	var paid int
	err := db.QueryRow("SELECT paid FROM registrations WHERE student_id=? AND performance_id=?", studentID, performanceID).Scan(&paid)
	if err != nil {
		return fmt.Errorf("未找到报名记录")
	}
	if paid == 1 {
		return fmt.Errorf("该学员此展演已缴费")
	}
	_, err = db.Exec("UPDATE registrations SET paid=1 WHERE student_id=? AND performance_id=?", studentID, performanceID)
	if err != nil {
		return err
	}
	return nil
}

func GetMonthlyStats(db *sql.DB) (MonthlyStat, error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	var st MonthlyStat
	err := db.QueryRow("SELECT COUNT(*) FROM performances WHERE date>=?", monthStart).Scan(&st.PerformanceCount)
	if err != nil {
		return st, err
	}
	err = db.QueryRow("SELECT COUNT(*) FROM registrations WHERE performance_id IN (SELECT id FROM performances WHERE date>=?)", monthStart).Scan(&st.TotalParticipants)
	if err != nil {
		return st, err
	}
	return st, nil
}

func GetStyleDistribution(db *sql.DB) ([]StyleDist, error) {
	rows, err := db.Query("SELECT dance_type, COUNT(*) as cnt FROM students GROUP BY dance_type ORDER BY cnt DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []StyleDist
	for rows.Next() {
		var d StyleDist
		if err := rows.Scan(&d.DanceType, &d.Count); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, nil
}
