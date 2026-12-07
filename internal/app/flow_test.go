package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/g6r-car/demo/internal/config"
	"github.com/g6r-car/demo/internal/logging"
	"github.com/g6r-car/demo/internal/storage"
	driver "github.com/go-sql-driver/mysql"
)

// Use a separate disposable MySQL schema. Tests intentionally leave their fixtures there.
func TestMySQLDealerFlow(t *testing.T) {
	dsn := os.Getenv("G6R_TEST_DSN")
	if dsn == "" {
		t.Skip("set G6R_TEST_DSN to an isolated *_test database")
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatal("dedicated *_test database required")
	}
	db, err := storage.Open(context.Background(), dsn, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	app, err := New(db, config.Config{DemoLogin: true, Uploads: t.TempDir(), Web: t.TempDir()}, logging.New())
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Routes()
	call := func(method, path, token string, payload any) (int, []byte) {
		data, _ := json.Marshal(payload)
		r := httptest.NewRequest(method, "/api"+path, bytes.NewReader(data))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code, w.Body.Bytes()
	}
	check := func(method, path, token string, payload any, want int) []byte {
		t.Helper()
		status, b := call(method, path, token, payload)
		if status != want {
			t.Fatalf("%s %s: HTTP %d, want %d: %s", method, path, status, want, b)
		}
		return b
	}
	field := func(b []byte, name string) string {
		t.Helper()
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil || m[name] == "" {
			t.Fatalf("errMissing %s: %s", name, b)
		}
		return m[name]
	}
	owner := field(check("POST", "/auth/admin", "", map[string]string{"username": "qinghe", "password": "test-password"}, 200), "token")
	bOwner := field(check("POST", "/auth/admin", "", map[string]string{"username": "yuanshan", "password": "test-password"}, 200), "token")
	staff := field(check("POST", "/auth/demo", "", map[string]string{"persona": "employee"}, 200), "token")
	buyer := field(check("POST", "/auth/demo", "", map[string]string{"persona": "buyer"}, 200), "token")
	a := "/shops/qinghe/"
	b := "/shops/yuanshan/"
	code := field(check("POST", a+"manage/invites", owner, nil, 200), "code")
	check("POST", "/bind", staff, map[string]string{"code": code}, 200)
	check("POST", "/bind", buyer, map[string]string{"code": code}, 400)
	check("GET", b+"manage/vehicles", staff, nil, 403)
	check("POST", a+"manage/invites", staff, nil, 403)
	check("GET", a+"manage/bookings", buyer, nil, 403)
	var imageBody bytes.Buffer
	mw := multipart.NewWriter(&imageBody)
	part, err := mw.CreateFormFile("photo", "sample.png")
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(part, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	mw.Close()
	r := httptest.NewRequest("POST", "/api"+a+"manage/photos", &imageBody)
	r.Header.Set("Authorization", "Bearer "+staff)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	car := Vehicle{Model: "验收车辆", Registered: "2020-05", KM: 40500, Price: 97800, Notes: "演示车况", Photos: []string{field(w.Body.Bytes(), "url")}, Status: "draft"}
	if err = json.Unmarshal(check("POST", a+"manage/vehicles", staff, car, 200), &car); err != nil {
		t.Fatal(err)
	}
	vid := fmt.Sprint(car.ID)
	check("GET", a+"vehicles/"+vid, "", nil, 404)
	car.Status = "published"
	check("PUT", a+"manage/vehicles/"+vid, staff, car, 200)
	check("GET", a+"vehicles/"+vid, "", nil, 200)
	check("GET", b+"vehicles/"+vid, "", nil, 404)
	check("PUT", a+"manage/vehicles/"+vid, bOwner, car, 403)
	check("POST", b+"manage/vehicles", bOwner, car, 400)
	req := requestBooking{Vehicle: car.ID, Contact: "演示买家", Phone: "13800001234", Key: randomID(12), Arrival: time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)}
	check("POST", b+"bookings", buyer, req, 404)
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for n := 0; n < 8; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status, out := call("POST", a+"bookings", buyer, req)
			var res map[string]string
			if err := json.Unmarshal(out, &res); err != nil || status != 200 || res["id"] == "" {
				t.Errorf("retry: HTTP %d %s", status, out)
				return
			}
			ids <- res["id"]
		}()
	}
	wg.Wait()
	close(ids)
	var id string
	for s := range ids {
		if id != "" && id != s {
			t.Fatal("duplicate appointment")
		}
		id = s
	}
	if id == "" {
		t.FailNow()
	}
	req2 := req
	req2.Key = randomID(12)
	second := field(check("POST", a+"bookings", staff, req2, 200), "id")
	mine := string(check("GET", a+"bookings", buyer, nil, 200))
	if !strings.Contains(mine, id) || strings.Contains(mine, second) {
		t.Fatal("buyer scope")
	}
	if strings.Contains(string(check("GET", b+"bookings", buyer, nil, 200)), id) {
		t.Fatal("tenant scope")
	}
	check("PATCH", a+"manage/bookings/"+id, bOwner, map[string]string{"status": "confirmed"}, 403)
	set := func(id, status string, want int) {
		check("PATCH", a+"manage/bookings/"+id, staff, map[string]string{"status": status}, want)
	}
	set(id, "arrived", 409)
	set(id, "confirmed", 200)
	set(id, "arrived", 200)
	set(id, "cancelled", 409)
	set(second, "cancelled", 200)
	car.Status = "offline"
	check("PUT", a+"manage/vehicles/"+vid, staff, car, 200)
	if !strings.Contains(string(check("GET", a+"vehicles/"+vid, "", nil, 200)), "offline") {
		t.Fatal("old card status")
	}
	if got := field(check("POST", a+"bookings", buyer, req, 200), "id"); got != id {
		t.Fatal("retry after unpublishing")
	}
	req.Key = randomID(12)
	check("POST", a+"bookings", buyer, req, 409)
	bookings := []Booking{}
	if err = json.Unmarshal(check("GET", a+"bookings", buyer, nil, 200), &bookings); err != nil {
		t.Fatal(err)
	}
	var arrived bool
	for _, booking := range bookings {
		if booking.ID == id && booking.Status == "arrived" {
			arrived = true
		}
	}
	if !arrived {
		t.Fatal("buyer cannot see final status")
	}
	app.Cfg.DemoLogin = false
	handler = app.Routes()
	check("POST", "/auth/demo", "", nil, 404)
	check("GET", "/me", buyer, nil, 401)
}
