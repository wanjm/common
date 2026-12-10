package common

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileNameGenerators(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.Local)
	fileGen := NewApplicationFileGenerator("/var/log/myapp", "myapp")
	if got, want := fileGen.GenName(now), filepath.Join("/var/log/myapp", "myapp-2026-12-10.log"); got != want {
		t.Fatalf("ApplicationFileGenerator = %s, want %s", got, want)
	}
	groupGen := NewApplicationGroupFileGenerator("/var/log/myapp", "myapp")
	if got, want := groupGen.GenName(now), filepath.Join("/var/log/myapp", "2026-12-10", "myapp.log"); got != want {
		t.Fatalf("ApplicationGroupFileGenerator = %s, want %s", got, want)
	}
}

func TestDailyFileWrite(t *testing.T) {
	dir := t.TempDir()
	day := time.Now().Format("2006-01-02")
	daily := NewDailyFile(NewApplicationFileGenerator(dir, "myapp"), time.Local)
	t.Cleanup(func() { _ = daily.Close() })
	if _, err := daily.Write([]byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "myapp-"+day+".log")
	body, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "hello\n" {
		t.Fatalf("file = %q", body)
	}
	if _, err := daily.Write([]byte("again\n")); err != nil {
		t.Fatal(err)
	}
	body, err = os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "hello\nagain\n" {
		t.Fatalf("file = %q", body)
	}
}

func TestDailyFileGenNameOncePerDay(t *testing.T) {
	dir := t.TempDir()
	gen := &countGen{dir: dir}
	daily := NewDailyFile(gen, time.Local)
	t.Cleanup(func() { _ = daily.Close() })
	if _, err := daily.Write([]byte("a\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := daily.Write([]byte("b\n")); err != nil {
		t.Fatal(err)
	}
	if gen.n != 1 {
		t.Fatalf("GenName calls = %d, want 1", gen.n)
	}
	daily.day = daily.day.Add(-time.Duration(dayMillis+1) * time.Millisecond)
	if _, err := daily.Write([]byte("c\n")); err != nil {
		t.Fatal(err)
	}
	if gen.n != 2 {
		t.Fatalf("GenName calls = %d, want 2", gen.n)
	}
}

type countGen struct {
	dir string
	n   int
}

func (g *countGen) GenName(now time.Time) string {
	g.n++
	return filepath.Join(g.dir, "app-"+now.Format("2006-01-02")+".log")
}
