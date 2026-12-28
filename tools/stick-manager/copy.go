package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type CopyState struct {
	Running  bool     `json:"running"`
	Finished bool     `json:"finished"`
	Stopped  bool     `json:"stopped"`
	Error    string   `json:"error,omitempty"`
	Files    int      `json:"files"`
	Done     int      `json:"done"`
	Skipped  int      `json:"skipped"` // already there
	Bytes    int64    `json:"bytes"`
	BytesAll int64    `json:"bytesAll"`
	Current  string   `json:"current"`
	Problems []string `json:"problems,omitempty"`
}

type job struct {
	from, to string
	size     int64
}

// planCopy lists the files to copy. Nothing on the stick is ever replaced.
func planCopy(games []*Game, stick string, on map[string]int64) (jobs []job, skipped int, problems []string) {
	planned := map[string]job{}
	for _, g := range games {
		dir := "WHDLoad"
		if g.Type == "adf" {
			dir = filepath.Join("ADF", g.Sub)
		}
		for _, d := range g.Disks {
			name := filepath.Base(d.Path)
			low := strings.ToLower(name)
			if size, ok := on[low]; ok {
				if size == d.Size {
					skipped++
				} else {
					problems = append(problems, name+": not copied, because a different file with this name is already on the stick")
				}
				continue
			}
			if p, ok := planned[low]; ok {
				if p.from != d.Path && p.size != d.Size {
					problems = append(problems, d.Path+": not copied, because you also chose a different file with this name")
				}
				continue // two versions of a game can share a disk
			}
			j := job{d.Path, filepath.Join(stick, dir, name), d.Size}
			planned[low] = j
			jobs = append(jobs, j)
		}
	}
	return
}

var errStopped = errors.New("stopped")

func copyOne(j job, progress func(int64), stop func() bool) (err error) {
	in, err := os.Open(j.from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err = os.MkdirAll(filepath.Dir(j.to), 0o755); err != nil {
		return err
	}
	part := j.to + ".part" // a half copied file never has a name that the launcher would show
	out, err := os.Create(part)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			out.Close()
			os.Remove(part)
		}
	}()
	buf := make([]byte, 1<<18)
	var n int64
	for {
		if stop() {
			return errStopped
		}
		k, e := in.Read(buf)
		if k > 0 {
			if _, err = out.Write(buf[:k]); err != nil {
				return err
			}
			n += int64(k)
			progress(int64(k))
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if n != j.size {
		return fmt.Errorf("the file changed since the scan, so scan again")
	}
	if err = out.Sync(); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	if i, e := in.Stat(); e == nil {
		os.Chtimes(part, i.ModTime(), i.ModTime())
	}
	if _, e := os.Lstat(j.to); e == nil {
		return fmt.Errorf("a file with this name has appeared on the stick")
	}
	return os.Rename(part, j.to)
}

func runCopy(jobs []job, tell func(func(*CopyState)), stop func() bool) {
	row := 0
	for _, j := range jobs {
		name := filepath.Base(j.to)
		var got int64
		tell(func(s *CopyState) { s.Current = name })
		err := copyOne(j, func(n int64) { got += n; tell(func(s *CopyState) { s.Bytes += n }) }, stop)
		if err == errStopped {
			tell(func(s *CopyState) { s.Stopped = true; s.Bytes -= got })
			return
		}
		if err == nil {
			row = 0
			tell(func(s *CopyState) { s.Done++ })
			continue
		}
		row++
		tell(func(s *CopyState) {
			s.Bytes += j.size - got
			s.Problems = append(s.Problems, name+": "+plainError(err))
		})
		if row == 5 {
			tell(func(s *CopyState) {
				s.Error = "Stopped after five errors in a row. Is the stick still connected, and is there room on it?"
			})
			return
		}
	}
}

func plainError(err error) string {
	var p *os.PathError
	if errors.As(err, &p) {
		err = p.Err
	}
	return err.Error()
}
